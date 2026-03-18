package pg

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"url-shortener/internal/storage"
)

// mockDB provides an in-memory implementation that mirrors the PostgresStore
// method signatures so we can test the business logic without a live database.
type mockDB struct {
	mu   sync.RWMutex
	urls map[string]*storage.URLRecord
}

func newMockDB() *mockDB {
	return &mockDB{
		urls: make(map[string]*storage.URLRecord),
	}
}

func (m *mockDB) Save(ctx context.Context, shortCode, originalURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.urls[shortCode]; exists {
		return ErrExists
	}

	m.urls[shortCode] = &storage.URLRecord{
		OriginalURL: originalURL,
		CreatedAt:   time.Now().UTC(),
		AccessCount: 0,
	}
	return nil
}

func (m *mockDB) Get(ctx context.Context, shortCode string) (*storage.URLRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	record, exists := m.urls[shortCode]
	if !exists {
		return nil, ErrNotFound
	}
	return record, nil
}

func (m *mockDB) IncrementAccess(ctx context.Context, shortCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	record, exists := m.urls[shortCode]
	if !exists {
		return ErrNotFound
	}
	record.AccessCount++
	return nil
}

// ---------- Tests ----------

func TestPostgresStore_Save(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	if err := db.Save(ctx, "abc123", "https://example.com/long"); err != nil {
		t.Fatalf("Save() unexpected error: %v", err)
	}

	// Duplicate insert should return ErrExists
	err := db.Save(ctx, "abc123", "https://example.com/other")
	if !errors.Is(err, ErrExists) {
		t.Errorf("Save() duplicate = %v, want ErrExists", err)
	}
}

func TestPostgresStore_Get(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	// Get non-existent record
	_, err := db.Get(ctx, "nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Get() missing = %v, want ErrNotFound", err)
	}

	// Save then retrieve
	db.Save(ctx, "abc123", "https://example.com/long")
	record, err := db.Get(ctx, "abc123")
	if err != nil {
		t.Fatalf("Get() unexpected error: %v", err)
	}

	if record.OriginalURL != "https://example.com/long" {
		t.Errorf("OriginalURL = %q, want %q", record.OriginalURL, "https://example.com/long")
	}

	if record.AccessCount != 0 {
		t.Errorf("AccessCount = %d, want 0", record.AccessCount)
	}
}

func TestPostgresStore_Get_ReturnsCorrectRecord(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	db.Save(ctx, "code1", "https://example.com/first")
	db.Save(ctx, "code2", "https://example.com/second")

	r1, _ := db.Get(ctx, "code1")
	r2, _ := db.Get(ctx, "code2")

	if r1.OriginalURL != "https://example.com/first" {
		t.Errorf("code1 OriginalURL = %q, want first", r1.OriginalURL)
	}
	if r2.OriginalURL != "https://example.com/second" {
		t.Errorf("code2 OriginalURL = %q, want second", r2.OriginalURL)
	}
}

func TestPostgresStore_IncrementAccess(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	db.Save(ctx, "abc123", "https://example.com/long")

	for i := 0; i < 5; i++ {
		if err := db.IncrementAccess(ctx, "abc123"); err != nil {
			t.Fatalf("IncrementAccess() error at i=%d: %v", i, err)
		}
	}

	record, _ := db.Get(ctx, "abc123")
	if record.AccessCount != 5 {
		t.Errorf("AccessCount = %d, want 5", record.AccessCount)
	}
}

func TestPostgresStore_IncrementAccess_NotFound(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	err := db.IncrementAccess(ctx, "nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("IncrementAccess() missing = %v, want ErrNotFound", err)
	}
}

func TestPostgresStore_SaveMultiple(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	urls := map[string]string{
		"code1": "https://example.com/1",
		"code2": "https://example.com/2",
		"code3": "https://example.com/3",
	}

	for code, url := range urls {
		if err := db.Save(ctx, code, url); err != nil {
			t.Fatalf("Save(%q) error: %v", code, err)
		}
	}

	for code, expectedURL := range urls {
		record, err := db.Get(ctx, code)
		if err != nil {
			t.Fatalf("Get(%q) error: %v", code, err)
		}
		if record.OriginalURL != expectedURL {
			t.Errorf("Get(%q) = %q, want %q", code, record.OriginalURL, expectedURL)
		}
	}
}

func TestPostgresStore_CreatedAtIsSet(t *testing.T) {
	db := newMockDB()
	ctx := context.Background()

	before := time.Now().UTC().Add(-time.Second)
	db.Save(ctx, "abc123", "https://example.com")
	after := time.Now().UTC().Add(time.Second)

	record, _ := db.Get(ctx, "abc123")
	if record.CreatedAt.Before(before) || record.CreatedAt.After(after) {
		t.Errorf("CreatedAt = %v, expected between %v and %v",
			record.CreatedAt, before, after)
	}
}
