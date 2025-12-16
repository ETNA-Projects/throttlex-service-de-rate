.PHONY: build run test clean docker-build docker-up docker-down

# Build the binary
build:
	go build -o bin/throttlex ./cmd/throttlex

# Run locally
run:
	go run cmd/throttlex/main.go

# Run tests
test:
	go test -v -race -coverprofile=coverage.out ./...

# Coverage report
coverage: test
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html

# Docker build
docker-build:
	docker-compose build

# Start services
docker-up:
	docker-compose up -d

# Stop services
docker-down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f throttlex-api

# Format code
fmt:
	go fmt ./...

# Lint
lint:
	golangci-lint run

# Download dependencies
deps:
	go mod download
	go mod tidy

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  run          - Run locally"
	@echo "  test         - Run tests"
	@echo "  coverage     - Generate coverage report"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-up    - Start services with Docker Compose"
	@echo "  docker-down  - Stop Docker services"
	@echo "  logs         - View container logs"
	@echo "  fmt          - Format code"
	@echo "  lint         - Run linter"
	@echo "  clean        - Clean build artifacts"
