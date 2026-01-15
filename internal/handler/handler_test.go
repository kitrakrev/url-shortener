package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"url-shortener/internal/consistent"
	"url-shortener/internal/storage"
)

func TestShortenURL(t *testing.T) {
	store := storage.NewMemoryStore()
	ring := consistent.NewRing(150)
	ring.AddNode("test-node")
	h := NewHandler(store, ring, "test-node", "http://localhost:8080")

	tests := []struct {
		name       string
		url        string
		wantStatus int
	}{
		{"valid URL", "https://example.com/very/long/url", http.StatusCreated},
		{"empty URL", "", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(ShortenRequest{URL: tt.url})
			req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.ShortenURL(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("ShortenURL() status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestRedirectURL(t *testing.T) {
	store := storage.NewMemoryStore()
	ring := consistent.NewRing(150)
	ring.AddNode("test-node")
	h := NewHandler(store, ring, "test-node", "http://localhost:8080")

	// First create a short URL
	store.Save("abc123", "https://example.com/original")

	tests := []struct {
		name       string
		shortCode  string
		wantStatus int
	}{
		{"existing URL", "abc123", http.StatusMovedPermanently},
		{"non-existing URL", "nonexistent", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/"+tt.shortCode, nil)
			w := httptest.NewRecorder()

			h.RedirectURL(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("RedirectURL() status = %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusMovedPermanently {
				location := w.Header().Get("Location")
				if location != "https://example.com/original" {
					t.Errorf("Redirect location = %s, want https://example.com/original", location)
				}
			}
		})
	}
}

func TestHealthCheck(t *testing.T) {
	store := storage.NewMemoryStore()
	ring := consistent.NewRing(150)
	ring.AddNode("test-node")
	h := NewHandler(store, ring, "test-node", "http://localhost:8080")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	h.HealthCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HealthCheck() status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["status"] != "healthy" {
		t.Errorf("HealthCheck() status = %s, want healthy", resp["status"])
	}
}

func TestStats(t *testing.T) {
	store := storage.NewMemoryStore()
	ring := consistent.NewRing(150)
	ring.AddNode("test-node")
	h := NewHandler(store, ring, "test-node", "http://localhost:8080")

	// Create a short URL
	store.Save("abc123", "https://example.com/original")
	store.IncrementAccess("abc123")
	store.IncrementAccess("abc123")

	req := httptest.NewRequest(http.MethodGet, "/api/stats/abc123", nil)
	w := httptest.NewRecorder()

	h.Stats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Stats() status = %d, want %d", w.Code, http.StatusOK)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["access_count"].(float64) != 2 {
		t.Errorf("Stats() access_count = %v, want 2", resp["access_count"])
	}
}