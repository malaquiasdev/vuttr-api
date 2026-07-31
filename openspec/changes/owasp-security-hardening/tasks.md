## 1. Security Middleware Implementation

- [x] 1.1 Add Fiber Helmet security headers middleware and CORS in `cmd/api/main.go`.
- [x] 1.2 Add Fiber Rate Limiter middleware to `/auth/login` and `/auth/register` routes.
- [x] 1.3 Update `Makefile` with `audit` target using `govulncheck`.

## 2. Testing & Verification

- [x] 2.1 Write automated Go integration tests (`internal/handler/security_test.go`) for security response headers and rate limiting.
- [x] 2.2 Run `make test` to verify security tests pass cleanly.
- [x] 2.3 Execute `docker compose up --build -d` and verify security headers via `curl -i`.
