package metrics

import (
	"net/http"
	"sync"
	"time"
)

// Metrics holds application metrics
type Metrics struct {
	mu                 sync.RWMutex
	RequestsTotal      map[string]int64
	RequestsDuration   map[string][]time.Duration
	RequestsErrors     map[string]int64
	UrlsCreated        int64
	UrlsRedirected     int64
	CacheHits          int64
	CacheMisses        int64
	ActiveConnections  int64
}

// NewMetrics creates a new metrics instance
func NewMetrics() *Metrics {
	return &Metrics{
		RequestsTotal:    make(map[string]int64),
		RequestsDuration: make(map[string][]time.Duration),
		RequestsErrors:   make(map[string]int64),
	}
}

// RecordRequest records a request metric
func (m *Metrics) RecordRequest(endpoint string, duration time.Duration, err bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RequestsTotal[endpoint]++
	m.RequestsDuration[endpoint] = append(m.RequestsDuration[endpoint], duration)
	if len(m.RequestsDuration[endpoint]) > 1000 {
		m.RequestsDuration[endpoint] = m.RequestsDuration[endpoint][:1000]
	}
	if err {
		m.RequestsErrors[endpoint]++
	}
}

// RecordURLCreated increments URL creation counter
func (m *Metrics) RecordURLCreated() {
	m.mu.Lock()
	m.UrlsCreated++
	m.mu.Unlock()
}

// RecordRedirect increments redirect counter
func (m *Metrics) RecordRedirect() {
	m.mu.Lock()
	m.UrlsRedirected++
	m.mu.Unlock()
}

// RecordCacheHit increments cache hit counter
func (m *Metrics) RecordCacheHit() {
	m.mu.Lock()
	m.CacheHits++
	m.mu.Unlock()
}

// RecordCacheMiss increments cache miss counter
func (m *Metrics) RecordCacheMiss() {
	m.mu.Lock()
	m.CacheMisses++
	m.mu.Unlock()
}

// PrometheusHandler returns Prometheus-formatted metrics
func (m *Metrics) PrometheusHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.RLock()
		defer m.mu.RUnlock()

		w.Header().Set("Content-Type", "text/plain")
		output := ""

		// Request counts
		output += "# HELP url_shortener_requests_total Total requests by endpoint\n"
		output += "# TYPE url_shortener_requests_total counter\n"
		for endpoint, count := range m.RequestsTotal {
			output += "url_shortener_requests_total{endpoint=\"" + endpoint + "\"} " + itoa(count) + "\n"
		}

		// Error counts
		output += "\n# HELP url_shortener_errors_total Total errors by endpoint\n"
		output += "# TYPE url_shortener_errors_total counter\n"
		for endpoint, count := range m.RequestsErrors {
			output += "url_shortener_errors_total{endpoint=\"" + endpoint + "\"} " + itoa(count) + "\n"
		}

		// URL metrics
		output += "\n# HELP url_shortener_urls_created_total Total URLs created\n"
		output += "# TYPE url_shortener_urls_created_total counter\n"
		output += "url_shortener_urls_created_total " + itoa(m.UrlsCreated) + "\n"

		output += "\n# HELP url_shortener_redirects_total Total redirects served\n"
		output += "# TYPE url_shortener_redirects_total counter\n"
		output += "url_shortener_redirects_total " + itoa(m.UrlsRedirected) + "\n"

		// Cache metrics
		output += "\n# HELP url_shortener_cache_hits_total Total cache hits\n"
		output += "# TYPE url_shortener_cache_hits_total counter\n"
		output += "url_shortener_cache_hits_total " + itoa(m.CacheHits) + "\n"

		output += "\n# HELP url_shortener_cache_misses_total Total cache misses\n"
		output += "# TYPE url_shortener_cache_misses_total counter\n"
		output += "url_shortener_cache_misses_total " + itoa(m.CacheMisses) + "\n"

		w.Write([]byte(output))
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var neg bool
	if n < 0 {
		neg = true
		n = -n
	}
	var digits [20]byte
	pos := len(digits)
	for n > 0 {
		pos--
		digits[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		digits[pos] = '-'
	}
	return string(digits[pos:])
}