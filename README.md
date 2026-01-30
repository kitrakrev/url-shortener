# Distributed URL Shortener

A production-grade distributed URL shortener service built with Go, featuring consistent hashing, Redis caching, and PostgreSQL persistence.

## Architecture

- **Language**: Go 1.21+
- **Storage**: PostgreSQL (persistent) + Redis (cache)
- **Infra**: AWS (ECS/EKS), Docker, Kubernetes
- **Load Balancing**: NGINX with consistent hashing
- **Monitoring**: Health checks, Prometheus metrics

## Project Structure

```
url-shortener/
├── cmd/server/main.go          # Application entry point
├── internal/
│   ├── handler/                # HTTP handlers
│   ├── hash/                   # Base62 encoding
│   ├── consistent/             # Consistent hashing ring
│   └── storage/                # Memory, Redis, Postgres
├── deployments/
│   ├── docker/                 # Docker configs
│   ├── k8s/                    # Kubernetes manifests
│   └── aws/                    # AWS deployment scripts
├── Makefile
└── docker-compose.yml
```

## Quick Start

### Local Development

```bash
# Run with in-memory storage
make run

# Run with Docker Compose (Postgres + Redis)
make docker-compose-up

# Run tests
make test

# Health check
make health
```

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/shorten` | Create short URL |
| GET | `/{shortCode}` | Redirect to original URL |
| GET | `/api/stats/{shortCode}` | Get URL statistics |
| GET | `/health` | Health check |

### Example Usage

```bash
# Create short URL
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/very/long/url"}'

# Response
{
  "short_url": "http://localhost:8080/abc123",
  "original_url": "https://example.com/very/long/url",
  "created_at": "2026-01-15T10:00:00Z"
}

# Get stats
curl http://localhost:8080/api/stats/abc123
```

## Deployment

### Docker

```bash
make docker-build
make docker-run
```

### Kubernetes

```bash
make deploy-k8s
```

### AWS ECS

```bash
./deployments/aws/deploy.sh production us-east-1
```

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `NODE_ID` | Node identifier | `node-1` |
| `BASE_URL` | Base URL for short links | `http://localhost:8080` |
| `REDIS_ADDR` | Redis address | `localhost:6379` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `urlshortener` |
| `DB_PASSWORD` | Database password | `secret` |
| `DB_NAME` | Database name | `urlshortener` |

## License

MIT