## 1. Full-Text Search Implementation

- [x] 1.1 Update `Repository.List` interface signature and PostgreSQL query in `internal/tools/repository.go`.
- [x] 1.2 Update Fiber handler `ListTools` in `internal/handler/tools.go` to extract `c.Query("q")`.
- [x] 1.3 Update Swagger annotations and regenerate documentation (`make swagger`).

## 2. Testing & Verification

- [x] 2.1 Update automated integration tests in `internal/handler/tools_test.go` to test `GET /tools?q=query_term`.
- [x] 2.2 Run `make test` and verify all tests pass cleanly.
- [x] 2.3 Execute `docker compose up --build -d` and verify full-text search live via `curl`.
