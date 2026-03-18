//go:build stress

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	stressBaseURL  = "http://localhost:8080"
	stressStartRPS = 100
	stressEndRPS   = 10000
	stressStepRPS  = 500
	stressStepDur  = 10 * time.Second
)

// TestStressShorten ramps POST /api/shorten from 100 to 10000 req/s in steps
// of 500, holding each rate for 10s. It reports latency percentiles and error
// rates at every step.
func TestStressShorten(t *testing.T) {
	body := []byte(`{"url":"https://example.com/stress/test/url"}`)

	for rps := stressStartRPS; rps <= stressEndRPS; rps += stressStepRPS {
		t.Run(fmt.Sprintf("%d_rps", rps), func(t *testing.T) {
			rate := vegeta.Rate{Freq: rps, Per: time.Second}

			targeter := vegeta.NewStaticTargeter(vegeta.Target{
				Method: http.MethodPost,
				URL:    stressBaseURL + "/api/shorten",
				Body:   body,
				Header: http.Header{
					"Content-Type": []string{"application/json"},
				},
			})

			attacker := vegeta.NewAttacker()
			var metrics vegeta.Metrics

			for res := range attacker.Attack(targeter, rate, stressStepDur,
				fmt.Sprintf("shorten@%drps", rps)) {
				metrics.Add(res)
			}
			metrics.Close()

			reportStressMetrics(t, rps, &metrics)
		})
	}
}

// TestStressRedirect ramps GET /{code} from 100 to 10000 req/s. A short URL
// is seeded before the ramp begins.
func TestStressRedirect(t *testing.T) {
	shortCode := stressSeedURL(t)

	for rps := stressStartRPS; rps <= stressEndRPS; rps += stressStepRPS {
		t.Run(fmt.Sprintf("%d_rps", rps), func(t *testing.T) {
			rate := vegeta.Rate{Freq: rps, Per: time.Second}

			targeter := vegeta.NewStaticTargeter(vegeta.Target{
				Method: http.MethodGet,
				URL:    stressBaseURL + "/" + shortCode,
			})

			attacker := vegeta.NewAttacker(vegeta.Redirects(0))
			var metrics vegeta.Metrics

			for res := range attacker.Attack(targeter, rate, stressStepDur,
				fmt.Sprintf("redirect@%drps", rps)) {
				metrics.Add(res)
			}
			metrics.Close()

			reportStressMetrics(t, rps, &metrics)
		})
	}
}

// stressSeedURL creates a short URL via the API and returns the code.
func stressSeedURL(t *testing.T) string {
	t.Helper()

	body := []byte(`{"url":"https://example.com/stress/redirect/target"}`)
	resp, err := http.Post(stressBaseURL+"/api/shorten", "application/json",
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

	code := result.ShortURL[len(stressBaseURL)+1:]
	return code
}

func reportStressMetrics(t *testing.T, rps int, m *vegeta.Metrics) {
	t.Helper()
	t.Logf("[%5d req/s] requests=%d success=%.2f%% p50=%s p95=%s p99=%s max=%s errors=%d",
		rps,
		m.Requests,
		m.Success*100,
		m.Latencies.P50,
		m.Latencies.P95,
		m.Latencies.P99,
		m.Latencies.Max,
		len(m.Errors),
	)

	for code, count := range m.StatusCodes {
		t.Logf("  Status %s: %d", code, count)
	}

	if len(m.Errors) > 0 {
		for i, e := range m.Errors {
			if i >= 3 {
				t.Logf("  ... and %d more error types", len(m.Errors)-3)
				break
			}
			t.Logf("  Error: %s", e)
		}
	}
}
