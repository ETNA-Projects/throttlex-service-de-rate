# Architecture ThrottleX — Diagrammes

## 1. Diagramme de contexte système (C4 — Niveau 1)

```mermaid
graph TB
    subgraph Utilisateurs
        T[🧑‍💻 Tenant<br/>Application cliente]
        A[👤 Admin<br/>Opérateur plateforme]
    end

    subgraph ThrottleX[ThrottleX Rate Limiter]
        API[🔒 API Service<br/>Go / Gin]
    end

    T -->|POST /evaluate<br/>X-API-Key: txk_...| API
    A -->|POST /policies<br/>POST /api-keys<br/>X-API-Key: admin| API
    API -->|Métriques Prometheus| PROM[📊 Prometheus / Grafana]
    API -->|Logs JSON| LOGS[📋 Système de logs]
```

## 2. Diagramme de conteneurs (C4 — Niveau 2)

```mermaid
graph TB
    subgraph Client
        APP[Application Tenant]
    end

    subgraph Docker Compose
        subgraph API[throttlex-api :8080]
            GIN[Gin Router]
            MW_AUTH[Middleware Auth]
            MW_LOG[Middleware Logger]
            MW_MET[Middleware Metrics]
            HANDLERS[Handlers<br/>policies / evaluate / api-keys]
            SERVICE[Service<br/>Rate Limiter]
        end

        REDIS[(Redis 7<br/>Port 6379)]
    end

    APP -->|HTTP + X-API-Key| GIN
    GIN --> MW_AUTH
    MW_AUTH --> MW_LOG
    MW_LOG --> MW_MET
    MW_MET --> HANDLERS
    HANDLERS --> SERVICE
    SERVICE -->|Lua Scripts<br/>INCR/EXPIRE, HMGET/HMSET| REDIS
    HANDLERS -->|Policy CRUD| REDIS
    MW_AUTH -->|GetByKey| REDIS

    METRICS[/metrics endpoint/]
    MW_MET --> METRICS
```

## 3. Architecture interne — Clean Architecture

```mermaid
graph LR
    subgraph "cmd/throttlex"
        MAIN[main.go<br/>Bootstrap & Wiring]
    end

    subgraph "internal/"
        subgraph domain
            MODELS[models.go<br/>Policy, APIKey<br/>EvaluateRequest/Response]
        end

        subgraph handlers
            RLH[ratelimiter_handler.go<br/>CreatePolicy, GetPolicies<br/>Evaluate, Delete, Head]
            AKH[apikey_handler.go<br/>CreateAPIKey]
        end

        subgraph middleware
            AUTH[auth.go<br/>APIKeyAuth, RequireAdmin]
            LOG[logger.go<br/>StructuredLogger]
            MET[metrics.go<br/>PrometheusMiddleware]
        end

        subgraph service
            RLS[ratelimiter.go<br/>Lua: FixedWindow<br/>Lua: TokenBucket]
        end

        subgraph repository
            PPR[redis_policy_repo.go<br/>HSET/HGET + Cache]
            AKR[apikey_repo.go<br/>SET/GET/DEL]
        end
    end

    MAIN --> AUTH
    MAIN --> LOG
    MAIN --> MET
    MAIN --> RLH
    MAIN --> AKH
    RLH --> RLS
    RLS --> PPR
    AUTH --> AKR
    PPR --> MODELS
    AKR --> MODELS
```

## 4. Flux d'évaluation d'une requête

```mermaid
sequenceDiagram
    participant C as Client
    participant GIN as Gin Router
    participant AUTH as Auth Middleware
    participant LOG as Logger
    participant MET as Metrics
    participant H as Handler
    participant S as Service
    participant R as Redis

    C->>GIN: POST /evaluate {tenantId, route}
    GIN->>AUTH: X-API-Key: txk_xxx

    AUTH->>R: GET apikey:txk_xxx
    R-->>AUTH: {tenantId, role}

    alt Key not found
        AUTH-->>C: 401 Unauthorized
    end

    AUTH->>LOG: Set tenantId in context
    LOG->>MET: Pass through
    MET->>H: Evaluate(tenantId, route)

    H->>H: Check tenant isolation
    alt Non-admin evaluating other tenant
        H-->>C: 403 Forbidden
    end

    H->>S: Evaluate(req)
    S->>R: HGET policies:{tenantId} {route}
    R-->>S: Policy JSON

    alt Fixed Window
        S->>R: EVAL lua_fixed_window
        R-->>S: counter value
    else Token Bucket
        S->>R: EVAL lua_token_bucket
        R-->>S: [allowed, remaining]
    end

    S-->>H: {allow, remaining, limit, resetAt}
    H-->>C: 200 OK + X-RateLimit-* headers
```

## 5. Déploiement Docker

```mermaid
graph TB
    subgraph "docker-compose.yml"
        subgraph throttlex-api
            BUILD["Dockerfile<br/>Stage 1: golang:1.24-alpine (build)<br/>Stage 2: distroless (runtime)"]
            PORT1["Port 8080"]
        end

        subgraph throttlex-redis
            REDIS["redis:7-alpine<br/>Healthcheck: redis-cli ping"]
            PORT2["Port 6379"]
        end

        throttlex-api -->|REDIS_URL=throttlex-redis:6379| throttlex-redis
    end

    USER[Client HTTP] --> PORT1
    MONITOR[Prometheus] --> PORT1
```

## 6. Pipeline CI/CD

```mermaid
graph LR
    subgraph "Stage: quality"
        LINT[golangci-lint]
        FMT[gofmt check]
    end

    subgraph "Stage: test"
        TEST["go test<br/>+ Redis service<br/>Coverage ≥ 80%"]
    end

    subgraph "Stage: security"
        SAST[gosec SAST]
        SCA[govulncheck SCA]
        SBOM[CycloneDX SBOM]
    end

    subgraph "Stage: build"
        DOCKER[Docker Build<br/>Multi-stage]
    end

    subgraph "Stage: release"
        TAG["Release<br/>on git tag v*.*.*"]
    end

    LINT --> TEST
    FMT --> TEST
    TEST --> SAST
    TEST --> SCA
    TEST --> SBOM
    SAST --> DOCKER
    SCA --> DOCKER
    SBOM --> DOCKER
    DOCKER --> TAG
```
