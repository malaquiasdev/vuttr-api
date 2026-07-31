## Context

See `proposal.md` for motivation and project goals. The project requires a backend microservice written in Go inside `bossabox-backend-challenge/` to manage tool entities with database persistence, validation, tag searching, interactive Swagger documentation, and automated container orchestration via Docker and Docker Compose for local execution.

Architecture and directory layout follow the exact conventions of **`rd-food-api`**.

## Goals / Non-Goals

**Goals:**
- High-performance, low-latency Go (Golang 1.22+) microservice architecture aligned with `rd-food-api`.
- Fiber v2 (`github.com/gofiber/fiber/v2`) web framework.
- `pgx/v5` (`github.com/jackc/pgx/v5`) driver for native PostgreSQL connections and array handling (`text[]`).
- Indexed tag filtering using native PostgreSQL `ANY(tags)` array operator.
- Interactive Swagger UI served at `/api-docs` using `@gofiber/swagger` and `swaggo/swag`.
- Fully isolated local environment using `docker-compose.yml` (`docker compose up --build`).
- Multi-stage `Dockerfile` and `Makefile` (`make build`, `make run`, `make test`).

**Non-Goals:**
- Heavy ORM overhead (using `pgx` directly for optimal performance and explicit SQL).
- OAuth authentication integration (can be added as a future change).

## Directory Structure (Aligned with `rd-food-api`)

```
bossabox-backend-challenge/
├── cmd/
│   └── api/
│       └── main.go                 # Entry point, DB connection, middleware chain, Fiber router
├── internal/
│   ├── tools/
│   │   ├── tool.go                 # Tool struct, DTOs & validation tags
│   │   └── repository.go           # ToolRepository interface + PostgreSQL implementation (pgxpool)
│   ├── handler/
│   │   └── tools.go                # Fiber handlers: ListTools, CreateTool, DeleteTool
│   └── middleware/
│       └── logging.go              # Request logging middleware
├── migrations/                     # Raw SQL migration files
│   └── 001_create_tools_table.sql  # CREATE TABLE tools (...)
├── docs/                           # Swaggo auto-generated Swagger docs
│   ├── docs.go
│   └── swagger.json
├── Dockerfile                      # Multi-stage Go build
├── docker-compose.yml              # Local infrastructure (API + Postgres)
├── Makefile                        # Dev shortcuts (make run, make test, make build)
├── go.mod
└── go.sum
```

## Decisions

### Decision 1: Go 1.22+ with Fiber v2 Framework (`cmd/api/main.go`)
* **Rationale**: Identical entrypoint and framework selection as `rd-food-api`. Zero memory allocation router and ergonomic Fiber API.

### Decision 2: `pgx/v5` PostgreSQL Driver
* **Rationale**: Direct SQL performance and native support for PostgreSQL `text[]` arrays.

### Decision 3: Docker Multi-Stage Build & Compose
* **Rationale**: Multi-stage build isolates compile-time dependencies from the final image, resulting in a lightweight container (~20MB) and guaranteeing consistent local environment.

## Risks / Trade-offs

- [Database Readiness on Boot] → Docker Compose service healthcheck (`pg_isready`) prevents API container from starting before Postgres accepts connections.
