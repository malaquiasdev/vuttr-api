# VUTTR - Very Useful Tools to Remember API

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-blue.svg)](https://golang.org)
[![Framework](https://img.shields.io/badge/Framework-Fiber%20v2-00ACD7.svg)](https://gofiber.io)
[![Database](https://img.shields.io/badge/Database-PostgreSQL%2016-336791.svg)](https://www.postgresql.org)
[![Documentation](https://img.shields.io/badge/API--Docs-Swagger-85EA2D.svg)](http://localhost:3000/api-docs/)

A high-performance RESTful backend API microservice built with **Go (Golang)** and **Fiber v2** for managing developer tools.

The API manages a repository of developer tools, allowing creation, listing, tag-based filtering, deletion, and interactive OpenAPI documentation.

---

## 🛠 Tech Stack & Tools

- **Language:** Go 1.22+
- **Web Framework:** [Fiber v2](https://gofiber.io)
- **Database:** PostgreSQL 16 (`pgxpool` native driver with GIN indexed `text[]` tag arrays)
- **API Documentation:** OpenAPI 3.0 / Swagger UI (`@gofiber/swagger` + `swaggo/swag`)
- **Containerization:** Docker & Docker Compose (Multi-stage builds)
- **Validation:** `go-playground/validator`
- **Testing:** Go standard `testing` package & Fiber `app.Test()`

---

## 📁 Project Architecture

The project follows the standard Go layout conventions matching enterprise layered architecture:

```
vuttr-api/
├── cmd/
│   └── api/
│       └── main.go                 # Application entrypoint & dependency injection
├── internal/
│   ├── tools/
│   │   ├── tool.go                 # Domain entity & validation DTOs
│   │   └── repository.go           # PostgreSQL repository implementation (pgxpool)
│   ├── handler/
│   │   ├── tools.go                # Fiber HTTP route handlers
│   │   └── tools_test.go           # Automated HTTP integration test suite
│   └── middleware/
│       └── logging.go              # Request logging middleware
├── migrations/                     # Raw SQL migration scripts
│   └── 001_create_tools_table.sql  # Database schema & GIN indexes
├── docs/                           # Auto-generated Swagger specification
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── Dockerfile                      # Multi-stage Docker build
├── docker-compose.yml              # Local multi-container setup (API + Postgres)
├── Makefile                        # CLI commands (build, run, test, up, down)
├── go.mod
└── go.sum
```

---

## 🚀 Getting Started

### Prerequisites

Make sure you have installed locally:
- [Docker](https://www.docker.com/) & Docker Compose
- [Go 1.22+](https://golang.org/dl/) (optional if running exclusively via Docker)
- `make` (optional)

### Running with Docker Compose (Recommended)

1. Clone the repository and navigate to the project directory:
   ```bash
   cd vuttr-api
   ```

2. Spin up the API and PostgreSQL containers:
   ```bash
   docker compose up --build -d
   ```
   *Alternatively using Makefile:*
   ```bash
   make up
   ```

3. The API will be available at `http://localhost:3000`.

---

## ⚙️ Environment Variables

| Variable       | Required | Default (local only)                                                          | Description                                    |
| :------------- | :------: | :----------------------------------------------------------------------------- | :---------------------------------------------- |
| `JWT_SECRET`   |   Yes    | *(none — app refuses to start if unset)*                                       | Secret key used to sign/verify JWT access tokens. Must be set explicitly in every environment. |
| `DATABASE_URL` |    No    | `postgres://vuttr_user:vuttr_password@localhost:5432/vuttr_db?sslmode=disable` | PostgreSQL connection string.                  |
| `PORT`         |    No    | `3000`                                                                          | HTTP port the API listens on.                  |

---

## 📖 API Documentation

Interactive Swagger UI documentation is available at:
👉 **[http://localhost:3000/api-docs/](http://localhost:3000/api-docs/)**

To regenerate Swagger documentation after modifying handlers:
```bash
make swagger
```

---

## 🛰 Endpoints & Examples

| Method | Endpoint | Query Param | Status Code | Description |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/tools` | - | `200 OK` | List all tools |
| `GET` | `/tools` | `?tag=<name>` | `200 OK` | Filter tools by tag |
| `POST` | `/tools` | - | `201 Created` | Register a new tool |
| `DELETE` | `/tools/:id` | - | `204 No Content` | Remove a tool by ID |
| `GET` | `/api-docs/` | - | `200 OK` | Interactive Swagger UI |

### 1. List all tools
```bash
curl http://localhost:3000/tools
```

### 2. Filter tools by tag
```bash
curl "http://localhost:3000/tools?tag=node"
```

### 3. Create a tool
```bash
curl -X POST http://localhost:3000/tools \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Notion",
    "link": "https://notion.so",
    "description": "All in one workspace for notes and docs",
    "tags": ["organization", "planning", "collaboration"]
  }'
```

**Response (`201 Created`):**
```json
{
  "id": 1,
  "title": "Notion",
  "link": "https://notion.so",
  "description": "All in one workspace for notes and docs",
  "tags": [
    "organization",
    "planning",
    "collaboration"
  ]
}
```

### 4. Delete a tool
```bash
curl -i -X DELETE http://localhost:3000/tools/1
```

**Response (`204 No Content`)**

---

## 🧪 Running Tests

Execute the automated Go unit and integration test suite:

```bash
make test
```
*Or directly via Go:*
```bash
go test -v ./...
```

---

## 🧹 Stopping Infrastructure

To stop and remove containers and database volumes:

```bash
make down
```
*Or via Docker Compose:*
```bash
docker compose down -v
```
