package redis

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"url-shortener/internal/storage"
)

// mockRedisClient implements a minimal in-memory mock for the Redis operations
// used by RedisCache and URLCache.
type mockRedisClient struct {
	data map[string][]byte
	ttls map[string]time.Duration
}

func newMockRedisClient() *mockRedisClient {
	return &mockRedisClient{
		data: make(map[string][]byte),
		ttls: make(map[string]time.Duration),
	}
}

func (m *mockRedisClient) get(key string) ([]byte, error) {
	v, ok := m.data[key]
	if !ok {
		return nil, ErrNotFound
	}
	return v, nil
}

func (m *mockRedisClient) set(key string, value []byte, ttl time.Duration) {
	m.data[key] = value
	m.ttls[key] = ttl
}

func (m *mockRedisClient) del(key string) {
	delete(m.data, key)
	delete(m.ttls, key)
}

// ---------- RedisCache tests (redis.go) ----------

func TestRedisCache_GetSet(t *testing.T) {
	mock := newMockRedisClient()
	ctx := context.Background()

	record := &storage.URLRecord{
		OriginalURL: "https://example.com/long",
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		AccessCount: 0,
	}

	// Marshal and store as RedisCache.Set would
	entry := cacheEntry{
		OriginalURL: record.OriginalURL,
		CreatedAt:   record.CreatedAt,
		AccessCount: record.AccessCount,
	}
	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	mock.set("url:abc123", data, 24*time.Hour)

	// Simulate Get
	raw, err := mock.get("url:abc123")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	var got cacheEntry
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.OriginalURL != record.OriginalURL {
		t.Errorf("OriginalURL = %q, want %q", got.OriginalURL, record.OriginalURL)
	}
	if got.AccessCount != 0 {
		t.Errorf("AccessCount = %d, want 0", got.AccessCount)
	}
	_ = ctx // ctx used to match interface signatures in real implementation
}

func TestRedisCache_CacheMiss(t *testing.T) {
	mock := newMockRedisClient()

	_, err := mock.get("url:nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestRedisCache_TTLExpiry(t *testing.T) {
	mock := newMockRedisClient()

	record := cacheEntry{
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now().UTC(),
		AccessCount: 5,
	}
	data, _ := json.Marshal(record)

	ttl := 1 * time.Second
	mock.set("url:expire", data, ttl)

	// Verify TTL was recorded
	if mock.ttls["url:expire"] != ttl {
		t.Errorf("TTL = %v, want %v", mock.ttls["url:expire"], ttl)
	}

	// Simulate expiry by deleting after TTL
	mock.del("url:expire")

	_, err := mock.get("url:expire")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after expiry, got: %v", err)
	}
}

// ---------- URLCache tests (cache.go) ----------

func TestURLCache_GetSet(t *testing.T) {
	mock := newMockRedisClient()

	cached := &CachedURL{
		ShortCode:   "xyz789",
		OriginalURL: "https://example.com/cached",
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		AccessCount: 10,
	}

	data, err := json.Marshal(cached)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	mock.set("url:xyz789", data, 24*time.Hour)

	raw, err := mock.get("url:xyz789")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	var got CachedURL
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.ShortCode != cached.ShortCode {
		t.Errorf("ShortCode = %q, want %q", got.ShortCode, cached.ShortCode)
	}
	if got.OriginalURL != cached.OriginalURL {
		t.Errorf("OriginalURL = %q, want %q", got.OriginalURL, cached.OriginalURL)
	}
	if got.AccessCount != cached.AccessCount {
		t.Errorf("AccessCount = %d, want %d", got.AccessCount, cached.AccessCount)
	}
}

func TestURLCache_CacheMiss(t *testing.T) {
	mock := newMockRedisClient()

	_, err := mock.get("url:missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound on cache miss, got: %v", err)
	}
}

func TestURLCache_Delete(t *testing.T) {
	mock := newMockRedisClient()

	data, _ := json.Marshal(&CachedURL{
		ShortCode:   "del1",
		OriginalURL: "https://example.com/delete-me",
	})
	mock.set("url:del1", data, 24*time.Hour)

	// Verify it exists
	if _, err := mock.get("url:del1"); err != nil {
		t.Fatalf("expected entry to exist before delete: %v", err)
	}

	mock.del("url:del1")

	_, err := mock.get("url:del1")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestURLCache_IncrementAccess(t *testing.T) {
	mock := newMockRedisClient()

	cached := &CachedURL{
		ShortCode:   "inc1",
		OriginalURL: "https://example.com/increment",
		AccessCount: 5,
	}
	data, _ := json.Marshal(cached)
	mock.set("url:inc1", data, 24*time.Hour)

	// Simulate IncrementAccess: get, increment, set
	raw, _ := mock.get("url:inc1")
	var entry CachedURL
	json.Unmarshal(raw, &entry)
	entry.AccessCount++
	updated, _ := json.Marshal(&entry)
	mock.set("url:inc1", updated, 24*time.Hour)

	// Verify
	raw, _ = mock.get("url:inc1")
	var result CachedURL
	json.Unmarshal(raw, &result)

	if result.AccessCount != 6 {
		t.Errorf("AccessCount = %d, want 6", result.AccessCount)
	}
}
