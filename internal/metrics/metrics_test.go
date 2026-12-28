package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestErrorRateCountsOnlyServerErrors(t *testing.T) {
	m := NewRedirects()
	for _, status := range []int{302, 404, 410, 500} {
		handler := m.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	}
	if got := m.Snapshot().ErrorRate(); got != 25 {
		t.Fatalf("error rate = %v, want 25", got)
	}
}

func TestSinceIgnoresEarlierRequests(t *testing.T) {
	m := NewRedirects()
	m.observe(500, time.Millisecond)
	before := m.Snapshot()
	m.observe(302, 3*time.Millisecond)

	delta := m.Snapshot().Since(before)
	if delta.Requests != 1 || delta.ErrorRate() != 0 {
		t.Fatalf("delta = %+v", delta)
	}
	if p95 := delta.P95(); p95 <= 2 || p95 > 4 {
		t.Fatalf("p95 = %v, want within the 2-4 ms bucket", p95)
	}
}
