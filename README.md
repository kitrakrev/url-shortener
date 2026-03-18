# Distributed URL Shortener

<div align="center">

```
╔══════════════════════════════════════════════════════════════════╗
║                                                                  ║
║     ██╗   ██╗██████╗ ██╗         ███████╗██╗  ██╗ ██████╗ ██████╗ ████████╗    ║
║     ██║   ██║██╔══██╗██║         ██╔════╝██║  ██║██╔═══██╗██╔══██╗╚══██╔══╝    ║
║     ██║   ██║██████╔╝██║         ███████╗███████║██║   ██║██████╔╝   ██║       ║
║     ██║   ██║██╔══██╗██║         ╚════██║██╔══██║██║   ██║██╔══██╗   ██║       ║
║     ╚██████╔╝██║  ██║███████╗    ███████║██║  ██║╚██████╔╝██║  ██║   ██║       ║
║      ╚═════╝ ╚═╝  ╚═╝╚══════╝    ╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═╝   ╚═╝       ║
║                                                                  ║
║     Production-grade distributed URL shortener with              ║
║     consistent hashing, Redis caching, and OTel observability    ║
║                                                                  ║
╚══════════════════════════════════════════════════════════════════╝
```

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=flat-square&logo=postgresql)](https://postgresql.org)
[![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=flat-square&logo=redis)](https://redis.io)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker)](https://docker.com)
[![Kubernetes](https://img.shields.io/badge/K8s-Ready-326CE5?style=flat-square&logo=kubernetes)](https://kubernetes.io)

</div>

---

## 🎯 What is this? (Beginner Friendly)
Ever wondered how `bit.ly` or `t.co` works? This project is a **Distributed URL Shortener**! It takes a long, ugly web address and turns it into a short, easy-to-share link. It's built to handle *millions* of users at the same time by distributing the workload across multiple servers.

![Architecture Animation](https://raw.githubusercontent.com/karthikraja/distributed-url-shortener/main/docs/assets/architecture.gif)
*Note: The GIF above illustrates how a user request flows through the load balancer, hits the Go application, checks the Redis cache, and reads/writes to the PostgreSQL database.*

---

## Architecture

```mermaid
flowchart TB
    subgraph Client
        C[🌐 Client Request]
    end

    subgraph LoadBalancer["🔀 NGINX Load Balancer"]
        LB[Rate Limiting<br/>10r/s shorten · 100r/s redirect]
    end

    subgraph AppCluster["⚡ Go Application Cluster"]
        direction LR
        A1[Node 1<br/>:8080]
        A2[Node 2<br/>:8081]
        A3[Node 3<br/>:8082]
    end

    subgraph HashRing["🔗 Consistent Hashing"]
        HR[CRC32 Hash Ring<br/>150 virtual nodes/server<br/>Base62 short codes]
    end

    subgraph DataLayer["💾 Data Layer"]
        direction LR
        subgraph Redis["Redis Cache"]
            RC[Read-Through Cache<br/>TTL: 1h · Pool: 10]
        end
        subgraph PostgreSQL["PostgreSQL"]
            PG[Persistent Storage<br/>urls + url_metrics<br/>Connection Pool]
        end
    end

    subgraph Observability["📊 Observability"]
        direction LR
        OC[OTel Collector]
        PROM[Prometheus]
        GRAF[Grafana]
    end

    C --> LB
    LB --> A1 & A2 & A3
    A1 & A2 & A3 --> HR
    HR --> RC
    RC -->|Cache Miss| PG
    A1 & A2 & A3 -->|Traces & Metrics| OC
    OC --> PROM
    PROM --> GRAF

    style Client fill:#e1f5fe,stroke:#0288d1
    style LoadBalancer fill:#fff3e0,stroke:#f57c00
    style AppCluster fill:#e8f5e9,stroke:#388e3c
    style HashRing fill:#f3e5f5,stroke:#7b1fa2
    style DataLayer fill:#fce4ec,stroke:#c62828
    style Observability fill:#e0f2f1,stroke:#00695c
```

## Request Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant N as NGINX
    participant A as Go App
    participant R as Redis
    participant P as PostgreSQL
    participant O as OTel

    Note over C,O: POST /api/shorten
    C->>N: POST /api/shorten {url}
    N->>A: Forward (rate limited)
    A->>A: Base62(CRC32(url))
    A->>P: INSERT urls
    A->>R: SET cache
    A->>O: Export span
    A-->>C: {"short_url": "..."}

    Note over C,O: GET /{code} (Cache Hit)
    C->>N: GET /abc123
    N->>A: Forward
    A->>R: GET abc123
    R-->>A: Cache HIT ✓
    A->>P: INCREMENT access_count
    A-->>C: 301 Redirect

    Note over C,O: GET /{code} (Cache Miss)
    C->>N: GET /xyz789
    N->>A: Forward
    A->>R: GET xyz789
    R-->>A: Cache MISS ✗
    A->>P: SELECT url
    P-->>A: Original URL
    A->>R: SET xyz789 (backfill)
    A-->>C: 301 Redirect
```

## Project Structure

```
url-shortener/
├── cmd/server/
│   └── main.go                    # Entry point, HTTP server setup
├── internal/
│   ├── config/config.go           # Environment-based configuration
│   ├── handler/
│   │   ├── handler.go             # HTTP handlers (shorten, redirect, stats)
│   │   └── handler_test.go        # Handler unit tests
│   ├── hash/
│   │   ├── base62.go              # Base62 encoding/decoding
│   │   └── base62_test.go         # Encoding tests + benchmarks
│   ├── consistent/
│   │   ├── ring.go                # Consistent hashing ring (CRC32)
│   │   └── ring_test.go           # Distribution & balance tests
│   ├── storage/
│   │   ├── interface.go           # Store interface (Save, Get, IncrementAccess)
│   │   ├── memory.go              # In-memory implementation
│   │   ├── memory_test.go         # Memory store tests
│   │   ├── pg/postgres.go         # PostgreSQL with connection pooling
│   │   ├── pg/postgres_test.go    # PostgreSQL tests
│   │   ├── redis/redis.go         # Redis connection + ops
│   │   ├── redis/cache.go         # Read-through cache layer
│   │   └── redis/cache_test.go    # Cache behavior tests
│   ├── metrics/metrics.go         # Prometheus metrics collection
│   └── otel/otel.go               # OpenTelemetry tracer + middleware
├── tests/
│   ├── load_test.go               # Vegeta: 1000 req/s sustained
│   └── stress_test.go             # Vegeta: ramp to 10000 req/s
├── deployments/
│   ├── docker/
│   │   ├── init.sql               # DB schema + functions
│   │   └── nginx.conf             # Rate-limited reverse proxy
│   ├── k8s/                       # Full K8s manifests (HPA, secrets, etc.)
│   └── otel-collector-config.yaml # OTel Collector pipeline config
├── docker-compose.yml             # App + Redis + PostgreSQL + NGINX
├── docker-compose.monitoring.yml  # + OTel Collector + Prometheus + Grafana
├── Dockerfile                     # Multi-stage Go build → Alpine
├── Makefile                       # Build, test, deploy automation
├── .air.toml                      # Hot reload development config
└── go.mod
```

## Quick Start

```bash
# Clone and run with Docker Compose
make up                    # Start: app + redis + postgres + nginx

# Or run locally for development
make dev                   # Hot reload with Air

# Run full monitoring stack
make up-monitoring         # + OTel Collector + Prometheus + Grafana
```

## API

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/shorten` | Create short URL |
| `GET` | `/{shortCode}` | 301 redirect to original |
| `GET` | `/api/stats/{code}` | Click count + metadata |
| `GET` | `/health` | Service health (redis + pg) |
| `GET` | `/metrics` | Prometheus format metrics |

### Examples

```bash
# Shorten a URL
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://github.com/karthikraja/distributed-url-shortener"}'

# → {"short_url":"http://localhost:8080/4Kn2F","original_url":"...","created_at":"..."}

# Follow redirect
curl -I http://localhost:8080/4Kn2F
# → HTTP/1.1 301 Moved Permanently
# → Location: https://github.com/karthikraja/distributed-url-shortener

# Get stats
curl http://localhost:8080/api/stats/4Kn2F
# → {"code":"4Kn2F","clicks":42,"created_at":"2026-01-15T10:00:00Z"}
```

## Makefile Targets

```bash
make build            # Build Go binary
make up               # Docker Compose: app + redis + pg + nginx
make up-monitoring    # + OTel Collector + Prometheus + Grafana
make down             # Tear down all containers
make dev              # Hot reload with Air
make test             # Unit tests
make test-load        # Vegeta: 1000 req/s for 30s
make test-stress      # Vegeta: ramp to 10000 req/s
make migrate          # Run database migrations
make seed             # Populate sample URLs
make lint             # golangci-lint
make health           # Hit /health endpoint
```

## Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `NODE_ID` | Node identifier for hash ring | `node-1` |
| `BASE_URL` | Base URL for short links | `http://localhost:8080` |
| `REDIS_ADDR` | Redis address | `localhost:6379` |
| `POSTGRES_URL` | PostgreSQL connection string | `postgres://urlshortener:secret@localhost:5432/urlshortener?sslmode=disable` |
| `OTEL_ENDPOINT` | OTel Collector gRPC endpoint | `localhost:4317` |

## Load Testing

```mermaid
graph LR
    subgraph Vegeta["🔥 Vegeta Load Generator"]
        L[Load Test<br/>1000 req/s × 30s]
        S[Stress Test<br/>100→10000 req/s ramp]
    end

    subgraph Targets
        T1[POST /api/shorten]
        T2[GET /{code}]
    end

    subgraph Metrics["📈 Assertions"]
        M1[p99 < 50ms]
        M2[Success > 99%]
        M3[Zero 5xx errors]
    end

    L & S --> T1 & T2
    T1 & T2 --> M1 & M2 & M3
```

## Kubernetes Deployment

```mermaid
graph TB
    subgraph K8s["☸ Kubernetes Cluster"]
        subgraph NS["namespace: url-shortener"]
            SVC[Service<br/>ClusterIP]
            DEP[Deployment<br/>3 replicas]
            HPA[HPA<br/>3-10 pods<br/>CPU 70%]
            CM[ConfigMap]
            SEC[Secrets]
        end
        subgraph Data
            PG_SS[PostgreSQL<br/>StatefulSet]
            RD_DEP[Redis<br/>Deployment]
        end
    end

    SVC --> DEP
    HPA --> DEP
    DEP --> CM & SEC
    DEP --> PG_SS & RD_DEP
```

```bash
kubectl apply -f deployments/k8s/
```

## License

MIT
