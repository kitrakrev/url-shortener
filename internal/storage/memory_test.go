package storage

import (
	"testing"
)

func TestMemoryStore_Save(t *testing.T) {
	store := NewMemoryStore()

	err := store.Save("abc123", "https://example.com/long-url")
	if err != nil {
		t.Errorf("Failed to save URL: %v", err)
	}

	// Test duplicate save
	err = store.Save("abc123", "https://example.com/another-url")
	if err != ErrExists {
		t.Errorf("Expected ErrExists for duplicate, got: %v", err)
	}
}

func TestMemoryStore_Get(t *testing.T) {
	store := NewMemoryStore()

	// Test get non-existent
	_, err := store.Get("nonexistent")
	if err != ErrNotFound {
		t.Errorf("Expected ErrNotFound, got: %v", err)
	}

	// Save and retrieve
	store.Save("abc123", "https://example.com/long-url")
	record, err := store.Get("abc123")
	if err != nil {
		t.Errorf("Failed to get URL: %v", err)
	}

	if record.OriginalURL != "https://example.com/long-url" {
		t.Errorf("Expected https://example.com/long-url, got %s", record.OriginalURL)
	}
}

func TestMemoryStore_IncrementAccess(t *testing.T) {
	store := NewMemoryStore()
	store.Save("abc123", "https://example.com/long-url")

	// Increment multiple times
	for i := 0; i < 5; i++ {
		store.IncrementAccess("abc123")
	}

	record, _ := store.Get("abc123")
	if record.AccessCount != 5 {
		t.Errorf("Expected access count 5, got %d", record.AccessCount)
	}
}

func TestMemoryStore_GetNextID(t *testing.T) {
	store := NewMemoryStore()

	ids := make(map[uint64]bool)
	for i := 0; i < 100; i++ {
		id := store.GetNextID()
		if ids[id] {
			t.Errorf("Duplicate ID generated: %d", id)
		}
		ids[id] = true
	}
}

func TestMemoryStore_Concurrency(t *testing.T) {
	store := NewMemoryStore()

	// Concurrent writes
	done := make(chan bool)

	for i := 0; i < 100; i++ {
		go func(n int) {
			for j := 0; j < 10; j++ {
				id := store.GetNextID()
				shortCode := Encode(id)
				store.Save(shortCode, "https://example.com/"+shortCode)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}

	// Verify count
	store.mu.RLock()
	count := len(store.urls)
	store.mu.RUnlock()

	if count != 1000 {
		t.Errorf("Expected 1000 URLs, got %d", count)
	}
}

// Encode is copied from hash package for testing
const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func Encode(id uint64) string {
	if id == 0 {
		return string(base62Chars[0])
	}

	var result []byte
	for id > 0 {
		result = append(result, base62Chars[id%62])
		id /= 62
	}

	// Reverse
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}