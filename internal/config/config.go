package config

import (
	"os"
	"strconv"
)

// Config holds all application configuration
type Config struct {
	Port         string
	BaseURL      string
	NodeID       string
	PostgresURL  string
	RedisURL     string
	OTelEndpoint string
}

// Load reads configuration from environment variables with sensible defaults.
// The environment variable names match those used in docker-compose.yml and
// the flags defined in cmd/server/main.go.
func Load() *Config {
	return &Config{
		Port:         envOrDefault("PORT", "8080"),
		BaseURL:      envOrDefault("BASE_URL", "http://localhost:8080"),
		NodeID:       envOrDefault("NODE_ID", "node-1"),
		PostgresURL:  buildPostgresURL(),
		RedisURL:     envOrDefault("REDIS_ADDR", "localhost:6379"),
		OTelEndpoint: envOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
	}
}

// buildPostgresURL constructs a PostgreSQL connection string from individual
// environment variables, falling back to a single POSTGRES_URL if set.
func buildPostgresURL() string {
	if url := os.Getenv("POSTGRES_URL"); url != "" {
		return url
	}

	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "5432")
	user := envOrDefault("DB_USER", "urlshortener")
	password := envOrDefault("DB_PASSWORD", "secret")
	dbName := envOrDefault("DB_NAME", "urlshortener")
	sslMode := envOrDefault("DB_SSLMODE", "disable")

	return "host=" + host +
		" port=" + port +
		" user=" + user +
		" password=" + password +
		" dbname=" + dbName +
		" sslmode=" + sslMode
}

// PortInt returns the port as an integer, or 8080 if parsing fails.
func (c *Config) PortInt() int {
	p, err := strconv.Atoi(c.Port)
	if err != nil {
		return 8080
	}
	return p
}

// envOrDefault returns the value of the environment variable named by key,
// or the provided default value if the variable is unset or empty.
func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
