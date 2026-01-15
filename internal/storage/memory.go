package storage

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("URL not found")
	ErrExists   = errors.New("URL already exists")
)

// URLRecord stores URL mapping with metadata
type URLRecord struct {
	OriginalURL string
	CreatedAt   time.Time
	AccessCount int64
}

// MemoryStore implements in-memory storage
type MemoryStore struct {
	mu       sync.RWMutex
	urls     map[string]*URLRecord
	shortToID map[string]uint64
	counter  uint64
}

// NewMemoryStore creates a new memory store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls:      make(map[string]*URLRecord),
		shortToID: make(map[string]uint64),
		counter:   0,
	}
}

// Save stores a new URL mapping
func (s *MemoryStore) Save(shortCode, originalURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.urls[shortCode]; exists {
		return ErrExists
	}

	s.counter++
	s.urls[shortCode] = &URLRecord{
		OriginalURL: originalURL,
		CreatedAt:   time.Now(),
		AccessCount: 0,
	}
	s.shortToID[shortCode] = s.counter
	return nil
}

// Get retrieves the original URL by short code
func (s *MemoryStore) Get(shortCode string) (*URLRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, exists := s.urls[shortCode]
	if !exists {
		return nil, ErrNotFound
	}
	return record, nil
}

// IncrementAccess updates the access count
func (s *MemoryStore) IncrementAccess(shortCode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.urls[shortCode]
	if !exists {
		return ErrNotFound
	}
	record.AccessCount++
	return nil
}

// GetNextID returns the next available ID
func (s *MemoryStore) GetNextID() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++
	return s.counter
}
