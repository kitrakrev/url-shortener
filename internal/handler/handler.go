package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"url-shortener/internal/consistent"
	"url-shortener/internal/hash"
	"url-shortener/internal/storage"
)

// Handler manages HTTP requests
type Handler struct {
	store     *storage.MemoryStore
	ring      *consistent.Ring
	nodeID    string
	baseURL   string
}

// ShortenRequest represents the request body
type ShortenRequest struct {
	URL string `json:"url"`
}

// ShortenResponse represents the response
type ShortenResponse struct {
	ShortURL    string    `json:"short_url"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// ErrorResponse represents error responses
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// NewHandler creates a new HTTP handler
func NewHandler(store *storage.MemoryStore, ring *consistent.Ring, nodeID, baseURL string) *Handler {
	return &Handler{
		store:   store,
		ring:    ring,
		nodeID:  nodeID,
		baseURL: baseURL,
	}
}

// ShortenURL handles POST /api/shorten
func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	if req.URL == "" {
		h.sendError(w, http.StatusBadRequest, "Missing URL", "URL is required")
		return
	}

	// Generate short code
	id := h.store.GetNextID()
	shortCode := hash.GenerateShortURL(id)

	// Store the mapping
	if err := h.store.Save(shortCode, req.URL); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Storage error", err.Error())
		return
	}

	resp := ShortenResponse{
		ShortURL:    h.baseURL + "/" + shortCode,
		OriginalURL: req.URL,
		CreatedAt:   time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// RedirectURL handles GET /{shortCode}
func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	shortCode := strings.TrimPrefix(r.URL.Path, "/")
	if shortCode == "" {
		h.sendError(w, http.StatusBadRequest, "Missing short code", "Short code is required")
		return
	}

	record, err := h.store.Get(shortCode)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Not found", "Short URL not found")
		return
	}

	// Increment access count asynchronously
	go h.store.IncrementAccess(shortCode)

	w.Header().Set("Location", record.OriginalURL)
	w.WriteHeader(http.StatusMovedPermanently)
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"node_id": h.nodeID,
	})
}

// Stats handles GET /api/stats/{shortCode}
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	shortCode := strings.TrimPrefix(r.URL.Path, "/api/stats/")
	record, err := h.store.Get(shortCode)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Not found", "Short URL not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"short_code":   shortCode,
		"access_count": record.AccessCount,
		"created_at":   record.CreatedAt,
	})
}

func (h *Handler) sendError(w http.ResponseWriter, status int, err, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error:   err,
		Message: message,
	})
}
