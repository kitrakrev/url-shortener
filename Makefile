.PHONY: build run test clean docker-build docker-run deploy-aws deploy-k8s dev

BINARY_NAME=url-shortener
DOCKER_IMAGE=url-shortener:latest
AWS_REGION=us-east-1
K8S_NAMESPACE=url-shortener

# Build the binary
build:
	go build -o bin/$(BINARY_NAME) ./cmd/server

# Run locally
run:
	go run ./cmd/server

# Run with hot reload (requires air)
dev:
	air -c .air.toml

# Run tests
test:
	go test -v ./...

# Run with race detector
test-race:
	go test -race -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true

# Docker commands
docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run: docker-build
	docker run -p 8080:8080 $(DOCKER_IMAGE)

docker-compose-up:
	docker-compose up --build -d

docker-compose-down:
	docker-compose down

# Kubernetes commands
deploy-k8s:
	kubectl apply -f deployments/k8s/namespace.yaml
	kubectl apply -f deployments/k8s/configmap.yaml
	kubectl apply -f deployments/k8s/deployment.yaml
	kubectl apply -f deployments/k8s/service.yaml
	kubectl apply -f deployments/k8s/hpa.yaml

delete-k8s:
	kubectl delete -f deployments/k8s/

# AWS ECS deployment
deploy-aws:
	@echo "Deploying to AWS ECS..."
	aws ecs update-service --cluster url-shortener-cluster --service url-shortener-service --force-new-deployment --region $(AWS_REGION)

# Load testing
load-test:
	@echo "Running load test with hey..."
	hey -z 30s -c 100 -m POST -H "Content-Type: application/json" -d '{"url":"https://example.com/test"}' http://localhost:8080/api/shorten

# Health check
health:
	curl -s http://localhost:8080/health | jq .

# Format code
fmt:
	go fmt ./...

# Lint
lint:
	golangci-lint run

# All checks
check: fmt lint test
