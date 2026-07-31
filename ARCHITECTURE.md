# System Architecture & Design Document: VUTTR API

**Document Status:** Approved & Production Ready  
**Architect:** Antigravity AI (Staff Software Engineer)  
**Target Repository:** `https://github.com/malaquiasdev/vuttr-api`

---

## 1. Executive Summary & Core Objectives

VUTTR (Very Useful Tools to Remember) is an enterprise-ready backend microservice built in Go (Golang) for developer tool management. The system is designed for high throughput, low latency (p99 < 50ms), resilient data persistence, and robust OWASP Top 10 security standards.

### Key Quality Attributes
- **High Concurrency & Low Overhead:** Lightweight Go Fiber v2 framework over fasthttp.
- **Cache-Aside Architecture:** Redis read-caching delivering sub-5ms cached query responses.
- **Zero-Trust Security:** JWT Bearer authentication, bcrypt hashing, rate limiting, and Helmet HTTP response hardening.
- **Full Observability:** Structured `log/slog` JSON logs, `X-Request-ID` tracing, OpenTelemetry, and Prometheus metrics (`GET /metrics`).

---

## 2. C4 Architecture Diagrams

### Level 1: System Context Diagram

Visualizes how external actors and systems interact with VUTTR API.

```mermaid
C4Context
    title System Context Diagram - VUTTR API

    Person(developer, "Developer / Client", "Uses the VUTTR API to list, search, register, or delete developer tools.")
    System(vuttr_api, "VUTTR API", "Go Fiber Backend Microservice managing tools, authentication, and background workers.")
    SystemDb(postgres, "PostgreSQL 16", "Relational Database storing tools, users, favorites, and audit logs.")
    SystemDb(redis, "Redis 7", "In-Memory Cache storing query results & rate limiter state.")
    System_Ext(github, "GitHub OAuth2", "Third-party identity provider for social login.")
    System_Ext(webhook_client, "External Webhook Consumer", "External HTTP services receiving event notifications.")

    Rel(developer, vuttr_api, "HTTP REST / Bearer JWT / JSON", "HTTPS")
    Rel(vuttr_api, postgres, "Reads & Writes (pgxpool)", "TCP/5432")
    Rel(vuttr_api, redis, "Caches Queries & Rate Limits", "TCP/6379")
    Rel(vuttr_api, github, "Authenticates Users (OAuth2)", "HTTPS")
    Rel(vuttr_api, webhook_client, "Dispatches Event Webhooks", "HTTPS POST")
```

---

### Level 2: Container Diagram

Describes the internal containers and infrastructure building blocks.

```mermaid
graph TD
    Client["📱 Client / Frontend / CLI"] -->|HTTP / JSON| Router["Fiber HTTP Router & Middlewares"]
    
    subgraph VUTTR API Microservice [Go Runtime]
        Router --> AuthMW["Security & Auth Middleware<br/>(JWT, Helmet, RateLimiter, CORS, Slog)"]
        AuthMW --> ToolHandler["Tool Handler"]
        AuthMW --> AuthHandler["Auth Handler"]
        
        ToolHandler --> ToolRepo["Tool Repository"]
        AuthHandler --> AuthRepo["Auth Repository"]
        
        BackgroundWorker["Background Worker<br/>(Uptime Monitor & Webhooks)"]
    end

    subgraph Data Stores
        ToolRepo -->|Cache-Aside| Redis[("⚡ Redis 7 Cache")]
        ToolRepo -->|SQL Queries| Postgres[("🐘 PostgreSQL 16 DB")]
        AuthRepo -->|SQL Queries| Postgres
        BackgroundWorker -->|Ping Links & Dispatch| ExternalTool["🌐 Target Tool Sites"]
    end

    subgraph Observability
        Router --> Prometheus["📊 Prometheus Metrics (/metrics)"]
    end
```

---

### Level 3: Component Diagram (Internal Layering)

Shows clean architecture layering inside the Go codebase.

```mermaid
graph LR
    subgraph Presentation Layer
        A[cmd/api/main.go] --> B[internal/handler/tools.go]
        A --> C[internal/handler/auth.go]
        A --> D[internal/middleware/auth.go]
    end

    subgraph Domain & Business Logic
        B --> E[internal/tools/tool.go]
        C --> F[internal/auth/user.go]
        D --> G[internal/auth/jwt.go]
    end

    subgraph Data Access Layer
        B --> H[internal/tools/repository.go]
        C --> I[internal/auth/repository.go]
        H --> J[pgxpool.Pool]
        I --> J
    end
```

---

## 3. Core Data Flow Sequences

### Sequence 1: Authenticated Tool Creation (`POST /tools`)

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant MW as Middleware (JWT & RateLimit)
    participant H as ToolHandler
    participant R as ToolRepository
    participant DB as PostgreSQL
    participant Cache as Redis

    Client->>MW: POST /tools (Header: Bearer <jwt>)
    alt Invalid / Missing JWT Token
        MW-->>Client: 401 Unauthorized
    else Valid JWT Token
        MW->>H: Next() (Injects userID context)
        H->>H: Validate JSON Payload (go-playground/validator)
        alt Invalid Schema
            H-->>Client: 400 Bad Request
        else Valid Payload
            H->>R: Create(ctx, req)
            R->>DB: INSERT INTO tools (...) RETURNING id
            DB-->>R: Tool Record
            R->>Cache: Purge Cache ("tools:list:*")
            R-->>H: Tool Record
            H-->>Client: 201 Created (JSON Tool)
        end
    end
```

---

### Sequence 2: Cached Read Query (`GET /tools?q=search_term`)

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant H as ToolHandler
    participant Cache as Redis
    participant DB as PostgreSQL

    Client->>H: GET /tools?q=notion
    H->>Cache: GET "cache:tools:q=notion"
    alt Cache Hit
        Cache-->>H: Cached JSON Payload
        H-->>Client: 200 OK (Sub-5ms response)
    else Cache Miss
        H->>DB: SELECT * FROM tools WHERE title ILIKE '%notion%'...
        DB-->>H: SQL Result Rows
        H->>Cache: SETEX "cache:tools:q=notion" (TTL 300s)
        H-->>Client: 200 OK (Database response)
    end
```

---

## 4. Entity Relationship Diagram (ERD)

Database schema managed via versioned migrations (`golang-migrate/v4`).

```mermaid
erDiagram
    USERS {
        int id PK
        string email UK
        string password_hash
        timestamp created_at
    }

    TOOLS {
        int id PK
        string title
        string link
        string description
        string_array tags
    }

    USER_FAVORITES {
        int user_id FK
        int tool_id FK
        timestamp created_at
    }

    TOOL_VOTES {
        int user_id FK
        int tool_id FK
        int vote_value
        timestamp updated_at
    }

    WEBHOOKS {
        int id PK
        int user_id FK
        string target_url
        string secret_key
        string_array events
        timestamp created_at
    }

    USERS ||--o{ USER_FAVORITES : "favorites"
    TOOLS ||--o{ USER_FAVORITES : "is_favorited"
    USERS ||--o{ TOOL_VOTES : "casts_vote"
    TOOLS ||--o{ TOOL_VOTES : "receives_vote"
    USERS ||--o{ WEBHOOKS : "registers"
```

---

## 5. Non-Functional Requirements & Threat Model

### Performance & Scalability
- **Latency SLA:** `GET /tools` responses < 20ms (P95) and < 50ms (P99).
- **Concurrency:** Handles 10,000+ Requests Per Second (RPS) via Fiber non-blocking event loop.
- **Zero-Downtime Deployments:** Kubernetes Rolling Update strategy paired with `golang-migrate` non-breaking schema migrations.

### Security Controls (OWASP Top 10 - 2025)
1. **Injection Prevention:** 100% parameterized queries using `pgxpool`.
2. **Broken Access Control:** `middleware.Protected()` enforcing signed JWT claims on mutating routes.
3. **Brute Force Protection:** Two-tiered rate limiting (10 req/min on `/auth/*`, 100 req/min globally).
4. **Header Hardening:** Helmet middleware supplying `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, and `CORS` origin policies.
