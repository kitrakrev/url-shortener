package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"

	"url-shortener/internal/storage"
)

var ErrNotFound = errors.New("URL not found")

// CacheConfig holds Redis configuration
type CacheConfig struct {
	Addr         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	TTL          time.Duration
}

// RedisCache implements a Redis cache layer
type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisCache creates a new Redis cache
func NewRedisCache(cfg CacheConfig) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	ttl := cfg.TTL
	if ttl == 0 {
		ttl = 24 * time.Hour
	}

	return &RedisCache{
		client: client,
		ttl:    ttl,
	}, nil
}

// cacheEntry represents a cached URL record
type cacheEntry struct {
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
	AccessCount int64     `json:"access_count"`
}

// Get retrieves URL from cache
func (c *RedisCache) Get(ctx context.Context, shortCode string) (*storage.URLRecord, error) {
	key := "url:" + shortCode
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, err
	}

	return &storage.URLRecord{
		OriginalURL: entry.OriginalURL,
		CreatedAt:   entry.CreatedAt,
		AccessCount: entry.AccessCount,
	}, nil
}

// Set stores URL in cache
func (c *RedisCache) Set(ctx context.Context, shortCode string, record *storage.URLRecord) error {
	key := "url:" + shortCode
	entry := cacheEntry{
		OriginalURL: record.OriginalURL,
		CreatedAt:   record.CreatedAt,
		AccessCount: record.AccessCount,
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

// Delete removes URL from cache
func (c *RedisCache) Delete(ctx context.Context, shortCode string) error {
	key := "url:" + shortCode
	return c.client.Del(ctx, key).Err()
}

// IncrementAccess atomically increments access count in cache
func (c *RedisCache) IncrementAccess(ctx context.Context, shortCode string) error {
	key := "url:" + shortCode
	return c.client.HIncrBy(ctx, key, "access_count", 1).Err()
}

// GetMetrics returns cache statistics
func (c *RedisCache) GetMetrics(ctx context.Context) (map[string]interface{}, error) {
	info, err := c.client.Info(ctx, "stats").Result()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"info": info,
	}, nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// HealthCheck verifies Redis connectivity
func (c *RedisCache) HealthCheck(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}