package pg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"url-shortener/internal/storage"

	_ "github.com/lib/pq"
)

var (
	ErrNotFound = errors.New("URL not found")
	ErrExists   = errors.New("URL already exists")
)

// Config holds PostgreSQL configuration
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

// PostgresStore implements persistent storage using PostgreSQL
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgreSQL store
func NewPostgresStore(cfg Config) (*PostgresStore, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresStore{db: db}, nil
}

// Save stores a new URL mapping
func (s *PostgresStore) Save(ctx context.Context, shortCode, originalURL string) error {
	query := `
		INSERT INTO urls (short_code, original_url, created_at, access_count)
		VALUES ($1, $2, NOW(), 0)
		ON CONFLICT (short_code) DO NOTHING
	`

	result, err := s.db.ExecContext(ctx, query, shortCode, originalURL)
	if err != nil {
		return fmt.Errorf("failed to save URL: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrExists
	}

	return nil
}

// Get retrieves the original URL by short code
func (s *PostgresStore) Get(ctx context.Context, shortCode string) (*storage.URLRecord, error) {
	query := `
		SELECT original_url, created_at, access_count
		FROM urls
		WHERE short_code = $1
	`

	var record storage.URLRecord
	err := s.db.QueryRowContext(ctx, query, shortCode).Scan(
		&record.OriginalURL,
		&record.CreatedAt,
		&record.AccessCount,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	return &record, nil
}

// IncrementAccess increments the access count for a short code
func (s *PostgresStore) IncrementAccess(ctx context.Context, shortCode string) error {
	_, err := s.db.ExecContext(ctx, "SELECT increment_access($1)", shortCode)
	if err != nil {
		return fmt.Errorf("failed to increment access: %w", err)
	}
	return nil
}

// RecordMetric records access metrics
func (s *PostgresStore) RecordMetric(ctx context.Context, shortCode, userAgent, ipAddress, referrer string) error {
	query := `
		INSERT INTO url_metrics (short_code, accessed_at, user_agent, ip_address, referrer)
		VALUES ($1, NOW(), $2, $3, $4)
	`

	_, err := s.db.ExecContext(ctx, query, shortCode, userAgent, ipAddress, referrer)
	if err != nil {
		return fmt.Errorf("failed to record metric: %w", err)
	}

	return nil
}

// GetStats returns statistics for a short code
func (s *PostgresStore) GetStats(ctx context.Context, shortCode string) (*URLStats, error) {
	query := `
		SELECT short_code, original_url, created_at, access_count, last_accessed_at
		FROM get_url_stats($1)
	`

	var stats URLStats
	err := s.db.QueryRowContext(ctx, query, shortCode).Scan(
		&stats.ShortCode,
		&stats.OriginalURL,
		&stats.CreatedAt,
		&stats.AccessCount,
		&stats.LastAccessedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return &stats, nil
}

// Close closes the database connection
func (s *PostgresStore) Close() error {
	return s.db.Close()
}

// URLStats contains detailed URL statistics
type URLStats struct {
	ShortCode       string
	OriginalURL     string
	CreatedAt       time.Time
	AccessCount     int64
	LastAccessedAt  *time.Time
}