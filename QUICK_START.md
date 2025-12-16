# ThrottleX V0 - Quick Start Guide

## Prerequisites

- Docker Desktop (Windows/Mac) or Docker + Docker Compose (Linux)
- (Optional) Go 1.21+ for local development

## Option 1: Run with Docker Compose (Recommended)

### 1. Start Services

```powershell
docker-compose up --build
```

This will:
- Build the ThrottleX API image
- Start Redis container
- Start ThrottleX API container on port 8080

### 2. Verify Services are Running

```powershell
# Check health
curl http://localhost:8080/health

# Expected response:
# {"service":"throttlex","status":"ok"}
```

### 3. Create a Rate Limit Policy

```powershell
# Create policy for Free tier tenant (60 req/min)
curl -X POST http://localhost:8080/policies `
  -H "Content-Type: application/json" `
  -d '{
    "tenantId": "t-free-01",
    "scope": "TENANT",
    "algorithm": "SLIDING_WINDOW",
    "limit": 60,
    "windowSeconds": 60,
    "burst": 20
  }'
```

### 4. Test Rate Limiting

```powershell
# Evaluate a request
curl -X POST http://localhost:8080/evaluate `
  -H "Content-Type: application/json" `
  -d '{
    "tenantId": "t-free-01",
    "route": "/api/inference"
  }' -i

# Check response headers:
# X-RateLimit-Limit: 60
# X-RateLimit-Remaining: 59
# X-RateLimit-Reset: <unix_timestamp>
```

### 5. Get Policies

```powershell
curl http://localhost:8080/policies/t-free-01
```

### 6. View Logs (Structured JSON)

```powershell
docker-compose logs -f throttlex-api
```

Expected log format:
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

### 7. Stop Services

```powershell
docker-compose down
```

## Option 2: Run Locally (Development)

### 1. Start Redis

```powershell
docker run -d -p 6379:6379 --name redis redis:7-alpine
```

### 2. Run ThrottleX

```powershell
# Set environment
$env:REDIS_URL="localhost:6379"

# Run
go run cmd/throttlex/main.go
```

## Testing

### Run Unit Tests

```powershell
# Requires Redis running on localhost:6379
go test -v -race ./...
```

### Manual Testing Script

On Linux/Mac:
```bash
chmod +x demo.sh
./demo.sh
```

On Windows (PowerShell):
```powershell
# Use curl commands from demo.sh manually
```

## Architecture Notes

### Clean Architecture Layers

```
cmd/throttlex/main.go           → Entry point
  └─ handlers/                  → HTTP layer (Gin)
      └─ service/               → Business logic
          └─ repository/        → Data access (Redis)
              └─ domain/        → Models & contracts
```

### Fail-Open Mode

If Redis is unavailable:
- Service logs error
- Returns `allow: true` (fail-open)
- Ensures business continuity

### Rate Limiting Algorithm

V0 implements **Fixed Window**:
- Counter key: `counter:{tenantId}:{route}:{window_timestamp}`
- Atomic Redis INCR operation
- Automatic TTL expiration

## Next Steps

1. ✅ Service is running locally
2. ⏭️ Implement Token Bucket algorithm (Étape 3)
3. ⏭️ Add benchmarking with k6 (Étape 4)
4. ⏭️ Setup CI/CD pipeline (Étape 5)

## Troubleshooting

### Go not found on Windows

Go is not required to run with Docker Compose. If you want local development:

1. Download Go: https://go.dev/dl/
2. Install and restart terminal
3. Verify: `go version`

### Docker Compose fails

Check Docker Desktop is running:
```powershell
docker ps
```

### Redis connection error

Verify Redis is accessible:
```powershell
docker exec throttlex-redis redis-cli ping
# Expected: PONG
```

## API Reference

See OpenAPI spec: `ThrottleX_Context_Kit/ThrottleX_Context_Kit/openapi/rate_limiter.yaml`

Or test endpoints:
- `GET /health` - Health check
- `POST /policies` - Create policy
- `GET /policies/{tenantId}` - Get policies
- `POST /evaluate` - Evaluate rate limit
