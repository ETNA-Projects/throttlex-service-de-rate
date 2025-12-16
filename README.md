# ThrottleX - Rate Limiting Service V0

Multi-tenant API Rate Limiting & Quotas service built with Go, Redis, and Docker.

## Architecture

**Option A: Stateless + Redis (KV Distributed)**

- Clean Architecture with separated layers (domain, repository, service, handlers)
- Redis for distributed counters with TTL and atomic operations
- Fixed Window algorithm implementation
- Fail-open mode for resilience

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)

### Run with Docker Compose

```bash
docker-compose up --build
```

Service will be available at `http://localhost:8080`

### Run Locally (Development)

```bash
# Start Redis
docker run -d -p 6379:6379 redis:7-alpine

# Set environment
export REDIS_URL=localhost:6379

# Install dependencies
go mod download

# Run
go run cmd/throttlex/main.go
```

## API Endpoints

### Health Check
```bash
GET /health
```

### Create Policy
```bash
POST /policies
Content-Type: application/json

{
  "tenantId": "t-free-01",
  "scope": "TENANT",
  "algorithm": "SLIDING_WINDOW",
  "limit": 100,
  "windowSeconds": 60,
  "burst": 20
}
```

### Get Policies
```bash
GET /policies/{tenantId}
```

### Evaluate Rate Limit
```bash
POST /evaluate
Content-Type: application/json

{
  "tenantId": "t-free-01",
  "route": "/api/inference"
}
```

Response includes headers:
- `X-RateLimit-Limit`
- `X-RateLimit-Remaining`
- `X-RateLimit-Reset`

## Project Structure

```
.
├── cmd/
│   └── throttlex/
│       └── main.go                 # Entry point
├── internal/
│   ├── domain/
│   │   └── models.go               # Domain models
│   ├── repository/
│   │   └── redis_policy_repo.go   # Redis operations
│   ├── service/
│   │   └── ratelimiter.go         # Core logic
│   ├── handlers/
│   │   └── ratelimiter_handler.go # HTTP handlers
│   └── middleware/
│       └── logger.go               # Structured logging
├── Dockerfile                      # Multi-stage build
├── docker-compose.yml              # Local orchestration
└── go.mod                          # Dependencies
```

## Features

- ✅ Multi-tenant rate limiting
- ✅ Fixed Window algorithm with Redis
- ✅ Fail-open mode (allows traffic if Redis is down)
- ✅ Structured JSON logging
- ✅ OpenAPI compliant
- ✅ Docker ready
- ✅ Health checks

## Configuration

Environment variables:

- `REDIS_URL` - Redis connection (default: `localhost:6379`)
- `PORT` - HTTP port (default: `8080`)
- `GIN_MODE` - Gin mode: `debug` or `release`

## Logging

All logs are structured in JSON format:

```json
{
  "level": "info",
  "method": "POST",
  "path": "/evaluate",
  "status": 200,
  "latency": "2ms",
  "tenantId": "t-free-01",
  "message": "http_request"
}
```

## Next Steps (V1+)

- [ ] Token Bucket algorithm
- [ ] Sliding Window algorithm
- [ ] Metrics export (Prometheus)
- [ ] OpenTelemetry tracing
- [ ] Unit & integration tests
- [ ] Benchmarking with k6
