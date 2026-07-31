## 1. Observability Implementation

- [x] 1.1 Add dependencies (`github.com/prometheus/client_golang` and `github.com/gofiber/adaptor/v2`).
- [x] 1.2 Implement `slog` JSON request logger middleware and `requestid` middleware in `cmd/api/main.go`.
- [x] 1.3 Register `GET /metrics` Prometheus metrics route in `cmd/api/main.go`.

## 2. Testing & Verification

- [x] 2.1 Add automated integration tests (`internal/handler/observability_test.go`) verifying `X-Request-ID` header and `GET /metrics` response.
- [x] 2.2 Run `make test` and verify all tests pass cleanly.
- [x] 2.3 Execute `docker compose up --build -d` and verify `GET /metrics` live via `curl`.
