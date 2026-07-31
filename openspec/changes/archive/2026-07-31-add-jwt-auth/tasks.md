## 1. Dependencies & Database Setup

- [x] 1.1 Install Go dependencies (`github.com/golang-jwt/jwt/v5` and `golang.org/x/crypto/bcrypt`).
- [x] 1.2 Create SQL migration script (`migrations/002_create_users_table.sql`) for `users` table with unique email index.

## 2. Core Auth Implementation

- [x] 2.1 Implement `internal/auth/user.go` domain model, `RegisterRequest`, and `LoginRequest` validation DTOs.
- [x] 2.2 Implement `internal/auth/repository.go` using `pgxpool.Pool` for user creation and query by email.
- [x] 2.3 Implement `internal/auth/jwt.go` for JWT token generation and claim validation.
- [x] 2.4 Implement `internal/middleware/auth.go` Fiber middleware for extracting and validating Bearer tokens.
- [x] 2.5 Implement `internal/handler/auth.go` with Fiber handlers for `POST /auth/register` and `POST /auth/login`.

## 3. Router Wiring & Security Integration

- [x] 3.1 Wire auth handlers and middleware into `cmd/api/main.go`.
- [x] 3.2 Protect `POST /tools` and `DELETE /tools/:id` routes with `middleware.Protected()`.
- [x] 3.3 Add Swagger `@Security BearerAuth` annotations to handlers and regenerate OpenAPI docs (`make swagger`).

## 4. Testing & Verification

- [x] 4.1 Write automated Go integration tests (`internal/handler/auth_test.go`) covering registration, login, and protected route access.
- [x] 4.2 Run `make test` and verify unauthenticated `POST /tools` returns `401 Unauthorized`.
- [x] 4.3 Verify `docker compose up --build` runs cleanly with new migration and endpoints.
