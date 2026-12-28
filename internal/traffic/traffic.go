// Package traffic sends visits to a running environment and reads its metrics.
package traffic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/firmannf/mini-url-shortener/internal/metrics"
)

// Choice is a value and how often it occurs compared with the others.
type Choice struct {
	Value  string `json:"value"`
	Weight int    `json:"weight"`
}

// Profile describes a mix of visitors.
type Profile struct {
	Requests    int      `json:"requests"`
	Concurrency int      `json:"concurrency"`
	Codes       []Choice `json:"codes"`
	Referrers   []Choice `json:"referrers"`
}

// LoadProfile reads a profile from a JSON file.
func LoadProfile(path string) (Profile, error) {
	var profile Profile
	data, err := os.ReadFile(path)
	if err != nil {
		return profile, err
	}
	if err := json.Unmarshal(data, &profile); err != nil {
		return profile, fmt.Errorf("read %s: %w", path, err)
	}
	if profile.Requests < 1 || profile.Concurrency < 1 || total(profile.Codes) < 1 || total(profile.Referrers) < 1 {
		return profile, fmt.Errorf("%s: requests, concurrency, codes and referrers are required", path)
	}
	return profile, nil
}

// Run sends the profile's visits and returns the metrics for that period.
func Run(ctx context.Context, baseURL string, profile Profile, seed uint64) (metrics.Snapshot, error) {
	client := &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{MaxIdleConnsPerHost: profile.Concurrency},
	}
	defer client.CloseIdleConnections()

	before, err := read(ctx, client, baseURL)
	if err != nil {
		return metrics.Snapshot{}, err
	}

	type visit struct{ code, referrer string }
	visits := make(chan visit)
	failures := make(chan error, profile.Concurrency)
	var workers sync.WaitGroup
	for range profile.Concurrency {
		workers.Go(func() {
			var failed error
			for v := range visits {
				failed = errors.Join(failed, send(ctx, client, baseURL+"/"+v.code, v.referrer))
			}
			failures <- failed
		})
	}
	random := rand.New(rand.NewPCG(seed, seed))
	for range profile.Requests {
		visits <- visit{pick(random, profile.Codes), pick(random, profile.Referrers)}
	}
	close(visits)
	workers.Wait()
	close(failures)
	for failure := range failures {
		if failure != nil {
			return metrics.Snapshot{}, fmt.Errorf("send traffic: %w", failure)
		}
	}

	after, err := read(ctx, client, baseURL)
	if err != nil {
		return metrics.Snapshot{}, err
	}
	return after.Since(before), nil
}

func send(ctx context.Context, client *http.Client, url, referrer string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if referrer != "" {
		request.Header.Set("Referer", referrer)
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	_, _ = io.Copy(io.Discard, response.Body)
	return response.Body.Close()
}

func read(ctx context.Context, client *http.Client, baseURL string) (metrics.Snapshot, error) {
	var snapshot metrics.Snapshot
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/-/metrics", nil)
	if err != nil {
		return snapshot, err
	}
	response, err := client.Do(request)
	if err != nil {
		return snapshot, fmt.Errorf("read metrics: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return snapshot, fmt.Errorf("read metrics: status %d", response.StatusCode)
	}
	return snapshot, json.NewDecoder(response.Body).Decode(&snapshot)
}

func pick(random *rand.Rand, choices []Choice) string {
	n := random.IntN(total(choices))
	for _, choice := range choices {
		if n -= choice.Weight; n < 0 {
			return choice.Value
		}
	}
	return ""
}

func total(choices []Choice) int {
	sum := 0
	for _, choice := range choices {
		sum += choice.Weight
	}
	return sum
}
