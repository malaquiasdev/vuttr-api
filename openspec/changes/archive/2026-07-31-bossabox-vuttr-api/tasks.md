## 1. Project Initialization & Infrastructure (rd-food-api Pattern)

- [x] 1.1 Initialize Go module (`go mod init bossabox-vuttr-api`) inside `bossabox-backend-challenge/`.
- [x] 1.2 Add dependencies (`github.com/gofiber/fiber/v2`, `github.com/jackc/pgx/v5`, `github.com/go-playground/validator/v10`, `github.com/gofiber/swagger`).
- [x] 1.3 Create multi-stage `Dockerfile` and `Makefile` (`make build`, `make run`, `make test`, `make tidy`).
- [x] 1.4 Create `docker-compose.yml` defining `app` and `db` (PostgreSQL 16) services with healthchecks and persistent volumes.
- [x] 1.5 Create SQL migration script (`migrations/001_create_tools_table.sql`) defining `tools` table with `tags text[]`.

## 2. API Implementation (`cmd/api` & `internal/`)

- [x] 2.1 Implement `internal/tools/tool.go` domain structs and validation logic.
- [x] 2.2 Implement `internal/tools/repository.go` using `pgxpool.Pool` for PostgreSQL SQL queries (`SELECT`, `INSERT`, `DELETE`).
- [x] 2.3 Implement `internal/handler/tools.go` with Fiber handlers (`GET /tools`, `GET /tools?tag=`, `POST /tools`, `DELETE /tools/:id`).
- [x] 2.4 Setup `cmd/api/main.go` entrypoint initializing database connection, router, and graceful shutdown.
- [x] 2.5 Annotate Fiber handlers with Swaggo comments and generate Swagger docs at `/api-docs`.

## 3. Testing & Verification

- [x] 3.1 Write automated Go integration tests (`internal/handler/tools_test.go`) using Fiber's `app.Test()`.
- [x] 3.2 Execute `docker compose up --build` and verify `GET /tools`, `POST /tools`, `DELETE /tools/:id`, and `/api-docs` respond cleanly.
