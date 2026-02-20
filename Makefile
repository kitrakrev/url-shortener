.PHONY: build up down up-monitoring dev test test-race test-load test-stress migrate seed lint fmt clean health

BINARY_NAME=url-shortener
DOCKER_IMAGE=url-shortener:latest

build:
	go build -o bin/$(BINARY_NAME) ./cmd/server

up:
	docker compose up --build -d

up-monitoring:
	docker compose -f docker-compose.yml -f docker-compose.monitoring.yml up --build -d

down:
	docker compose down -v

dev:
	air -c .air.toml

test:
	go test -v ./...

test-race:
	go test -race -v ./...

test-load:
	@echo "Running load test (1000 req/s for 30s)..."
	go test -v -tags=load -run TestLoad ./tests/ -timeout 60s

test-stress:
	@echo "Running stress test (ramp to 10000 req/s)..."
	go test -v -tags=stress -run TestStress ./tests/ -timeout 120s

migrate:
	@echo "Applying migrations..."
	docker compose exec postgres psql -U urlshortener -d urlshortener -f /docker-entrypoint-initdb.d/init.sql

seed:
	@echo "Seeding sample data..."
	@for i in $$(seq 1 20); do \
		curl -s -X POST http://localhost:8080/api/shorten \
			-H "Content-Type: application/json" \
			-d "{\"url\":\"https://example.com/page/$$i\"}" > /dev/null; \
	done
	@echo "Seeded 20 sample URLs"

fmt:
	go fmt ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/
	docker compose down -v --rmi local 2>/dev/null || true

health:
	curl -s http://localhost:8080/health | python3 -m json.tool
