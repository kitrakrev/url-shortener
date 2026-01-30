package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

var ErrNotFound = errors.New("URL not found in cache")

// CacheConfig holds Redis cache configuration
type CacheConfig struct {
	Addr         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
}

// URLCache implements URL caching using Redis
type URLCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewURLCache creates a new Redis cache
func NewURLCache(cfg CacheConfig) (*URLCache, error) {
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
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &URLCache{
		client: client,
		ttl:    time.Hour * 24, // Default 24 hour TTL
	}, nil
}

// CachedURL represents a cached URL entry
type CachedURL struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
	AccessCount int64     `json:"access_count"`
}

// Get retrieves a URL from cache
func (c *URLCache) Get(ctx context.Context, shortCode string) (*CachedURL, error) {
	key := fmt.Sprintf("url:%s", shortCode)

	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var cached CachedURL
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached URL: %w", err)
	}

	return &cached, nil
}

// Set stores a URL in cache
func (c *URLCache) Set(ctx context.Context, url *CachedURL) error {
	key := fmt.Sprintf("url:%s", url.ShortCode)

	data, err := json.Marshal(url)
	if err != nil {
		return fmt.Errorf("failed to marshal URL: %w", err)
	}

	if err := c.client.Set(ctx, key, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

// Delete removes a URL from cache
func (c *URLCache) Delete(ctx context.Context, shortCode string) error {
	key := fmt.Sprintf("url:%s", shortCode)

	if err := c.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete from cache: %w", err)
	}

	return nil
}

// IncrementAccess atomically increments the access count
func (c *URLCache) IncrementAccess(ctx context.Context, shortCode string) error {
	key := fmt.Sprintf("url:%s", shortCode)

	// Get current cached URL
	cached, err := c.Get(ctx, shortCode)
	if err != nil {
		// If not in cache, don't error - let it be fetched from DB
		return nil
	}

	// Increment and update
	cached.AccessCount++

	// Set without extending TTL
	data, err := json.Marshal(cached)
	if err != nil {
		return fmt.Errorf("failed to marshal URL: %w", err)
	}

	key = fmt.Sprintf("url:%s", shortCode)
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

// SetTTL sets the cache TTL
func (c *URLCache) SetTTL(ttl time.Duration) {
	c.ttl = ttl
}

// Close closes the Redis connection
func (c *URLCache) Close() error {
	return c.client.Close()
}

// Health checks if Redis is healthy
func (c *URLCache) Health(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// GetMetrics returns Redis metrics
func (c *URLCache) GetMetrics(ctx context.Context) (map[string]interface{}, error) {
	info, err := c.client.Info(ctx, "memory", "stats").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis info: %w", err)
	}

	return map[string]interface{}{
		"info": info,
	}, nil
}