## Why

Build a backend RESTful API microservice in Go (Golang) for the BossaBox VUTTR (Very Useful Tools to Remember) technical challenge to manage a repository of developer tools with tag filtering, CRUD operations, OpenAPI documentation, and local Docker Compose containerization.

## What Changes

- Create a Go (Golang) REST API for managing `Tool` entities inside `bossabox-backend-challenge/`.
- Implement `GET /tools` with tag filter query parameter (`?tag=`).
- Implement `POST /tools` for tool creation with schema validation.
- Implement `DELETE /tools/:id` for tool removal.
- Configure PostgreSQL database with `pgx` driver.
- Configure local multi-container environment with `Dockerfile` and `docker-compose.yml` (`docker compose up`).
- Generate OpenAPI / Swagger interactive documentation at `/api-docs` using Fiber swagger plugin.

## Capabilities

### New Capabilities
- `vuttr-tools`: Tool repository CRUD operations, tag-based filtering, input validation, API documentation, and Docker Compose local execution.

### Modified Capabilities
<!-- None -->

## Impact

- Creates new Go application codebase in `bossabox-backend-challenge/`.
- Exposes REST API endpoints on port 3000.
- Provisions isolated PostgreSQL & API containers locally via Docker Compose.
