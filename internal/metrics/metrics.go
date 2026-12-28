// Package metrics counts redirect responses and how long they take.
package metrics

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Bounds are the upper edges, in milliseconds, of the response time buckets.
// The last bucket in a Snapshot holds everything slower.
var Bounds = []float64{0.25, 0.5, 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024}

// Snapshot is every redirect seen since the process started.
type Snapshot struct {
	Requests  int64   `json:"requests"`
	Errors5xx int64   `json:"errors_5xx"`
	Buckets   []int64 `json:"duration_buckets"`
}

// Redirects collects redirect metrics. It is safe for concurrent use.
type Redirects struct {
	mu   sync.Mutex
	data Snapshot
}

// NewRedirects returns an empty collector.
func NewRedirects() *Redirects {
	return &Redirects{data: Snapshot{Buckets: make([]int64, len(Bounds)+1)}}
}

// Wrap records the status and duration of each request to next.
func (m *Redirects) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(recorder, r)
		m.observe(recorder.status, time.Since(start))
	})
}

func (m *Redirects) observe(status int, took time.Duration) {
	ms := float64(took) / float64(time.Millisecond)
	bucket := 0
	for bucket < len(Bounds) && ms > Bounds[bucket] {
		bucket++
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.data.Requests++
	m.data.Buckets[bucket]++
	if status >= http.StatusInternalServerError {
		m.data.Errors5xx++
	}
}

// Snapshot returns a copy of the current totals.
func (m *Redirects) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := m.data
	copied.Buckets = append([]int64(nil), m.data.Buckets...)
	return copied
}

// ServeHTTP writes the current totals as JSON.
func (m *Redirects) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(m.Snapshot())
}

// Since returns what happened between an earlier snapshot and s.
func (s Snapshot) Since(earlier Snapshot) Snapshot {
	delta := Snapshot{
		Requests:  s.Requests - earlier.Requests,
		Errors5xx: s.Errors5xx - earlier.Errors5xx,
		Buckets:   append([]int64(nil), s.Buckets...),
	}
	for i := range earlier.Buckets {
		delta.Buckets[i] -= earlier.Buckets[i]
	}
	return delta
}

// ErrorRate is the percentage of redirect requests answered with a 5xx.
// 404 and 410 are correct answers, so they do not count.
func (s Snapshot) ErrorRate() float64 {
	if s.Requests == 0 {
		return 0
	}
	return 100 * float64(s.Errors5xx) / float64(s.Requests)
}

// P95 estimates the 95th percentile response time in milliseconds.
func (s Snapshot) P95() float64 {
	target := 0.95 * float64(s.Requests)
	var seen float64
	lower := 0.0
	for i, count := range s.Buckets {
		if i == len(Bounds) {
			break
		}
		if count > 0 && seen+float64(count) >= target {
			return lower + (Bounds[i]-lower)*(target-seen)/float64(count)
		}
		seen += float64(count)
		lower = Bounds[i]
	}
	return lower
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
