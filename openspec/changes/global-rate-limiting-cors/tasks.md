## 1. Rate Limiting & CORS Implementation

- [x] 1.1 Configure global rate limiter middleware (100 req/min) and explicit CORS in `cmd/api/main.go`.

## 2. Testing & Verification

- [x] 2.1 Update integration tests in `internal/handler/security_test.go` to test global rate limiter and CORS OPTIONS preflight.
- [x] 2.2 Run `make test` and verify all tests pass cleanly.
- [x] 2.3 Execute `docker compose up --build -d` and verify CORS headers live via `curl -I -X OPTIONS`.
