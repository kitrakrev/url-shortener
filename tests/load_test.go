//go:build load

package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	baseURL          = "http://localhost:8080"
	loadRate         = 1000
	loadDuration     = 30 * time.Second
	p99Threshold     = 500 * time.Millisecond
	successThreshold = 0.99
)

// TestLoadShorten sends POST /api/shorten requests at 1000 req/s for 30s.
func TestLoadShorten(t *testing.T) {
	rate := vegeta.Rate{Freq: loadRate, Per: time.Second}

	body := []byte(`{"url":"https://example.com/very/long/url/for/load/testing"}`)
	targeter := vegeta.NewStaticTargeter(vegeta.Target{
		Method: http.MethodPost,
		URL:    baseURL + "/api/shorten",
		Body:   body,
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
	})

	attacker := vegeta.NewAttacker()
	var metrics vegeta.Metrics

	for res := range attacker.Attack(targeter, rate, loadDuration, "POST /api/shorten") {
		metrics.Add(res)
	}
	metrics.Close()

	reportMetrics(t, "POST /api/shorten", &metrics)

	if metrics.Latencies.P99 > p99Threshold {
		t.Errorf("p99 latency %s exceeds threshold %s", metrics.Latencies.P99, p99Threshold)
	}

	if metrics.Success < successThreshold {
		t.Errorf("success rate %.2f%% below threshold %.2f%%",
			metrics.Success*100, successThreshold*100)
	}
}

// TestLoadRedirect sends GET /{code} requests at 1000 req/s for 30s.
// It first creates a short URL to redirect against.
func TestLoadRedirect(t *testing.T) {
	shortCode := seedShortURL(t)

	rate := vegeta.Rate{Freq: loadRate, Per: time.Second}

	targeter := vegeta.NewStaticTargeter(vegeta.Target{
		Method: http.MethodGet,
		URL:    baseURL + "/" + shortCode,
	})

	attacker := vegeta.NewAttacker(vegeta.Redirects(0)) // do not follow redirects
	var metrics vegeta.Metrics

	for res := range attacker.Attack(targeter, rate, loadDuration, "GET /{code}") {
		metrics.Add(res)
	}
	metrics.Close()

	reportMetrics(t, "GET /{code}", &metrics)

	if metrics.Latencies.P99 > p99Threshold {
		t.Errorf("p99 latency %s exceeds threshold %s", metrics.Latencies.P99, p99Threshold)
	}

	if metrics.Success < successThreshold {
		t.Errorf("success rate %.2f%% below threshold %.2f%%",
			metrics.Success*100, successThreshold*100)
	}
}

// seedShortURL creates a short URL via the API and returns the short code.
func seedShortURL(t *testing.T) string {
	t.Helper()

	body := []byte(`{"url":"https://example.com/redirect/target"}`)
	resp, err := http.Post(baseURL+"/api/shorten", "application/json",
		bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to seed short URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("unexpected status seeding URL: %d", resp.StatusCode)
	}

	var result struct {
		ShortURL string `json:"short_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode seed response: %v", err)
	}

	// Extract code from short URL (e.g., "http://localhost:8080/abc123" -> "abc123")
	code := result.ShortURL[len(baseURL)+1:]
	return code
}

func reportMetrics(t *testing.T, name string, m *vegeta.Metrics) {
	t.Helper()
	t.Logf("--- %s ---", name)
	t.Logf("  Requests:    %d", m.Requests)
	t.Logf("  Rate:        %.2f req/s", m.Rate)
	t.Logf("  Success:     %.2f%%", m.Success*100)
	t.Logf("  Latency p50: %s", m.Latencies.P50)
	t.Logf("  Latency p95: %s", m.Latencies.P95)
	t.Logf("  Latency p99: %s", m.Latencies.P99)
	t.Logf("  Latency max: %s", m.Latencies.Max)

	for code, count := range m.StatusCodes {
		t.Logf("  Status %s:   %d", code, count)
	}

	if len(m.Errors) > 0 {
		t.Logf("  Errors (%d unique):", len(m.Errors))
		for i, e := range m.Errors {
			if i >= 5 {
				t.Logf("    ... and %d more", len(m.Errors)-5)
				break
			}
			t.Logf("    - %s", e)
		}
	}
}
