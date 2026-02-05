package storage

import "context"

// Store defines the interface for URL storage backends
type Store interface {
	Save(ctx context.Context, shortCode, originalURL string) error
	Get(ctx context.Context, shortCode string) (*URLRecord, error)
	IncrementAccess(ctx context.Context, shortCode string) error
}
