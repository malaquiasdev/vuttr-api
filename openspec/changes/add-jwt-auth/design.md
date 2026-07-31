## Context

See `proposal.md` for motivation. The application currently allows unauthenticated write and delete operations. This change introduces user registration, login, and JWT-based protection for mutating endpoints (`POST /tools` and `DELETE /tools/:id`), resolving GitHub Issue [#1](https://github.com/malaquiasdev/bossabox-backend-challenge/issues/1).

## Goals / Non-Goals

**Goals:**
- Secure write (`POST /tools`) and delete (`DELETE /tools/:id`) endpoints with JWT Bearer token middleware.
- Create `users` PostgreSQL table (`id`, `email`, `password_hash`, `created_at`).
- Implement `POST /auth/register` and `POST /auth/login` endpoints.
- Use `golang-jwt/jwt/v5` for signing and validating JWT tokens (24h expiration).
- Use `golang.org/x/crypto/bcrypt` for hashing user passwords (cost 10).
- Update OpenAPI Swagger documentation at `/api-docs` with `BearerAuth` security definition.

**Non-Goals:**
- OAuth2 / Social login (Google, GitHub).
- Refresh tokens (can be added as a separate change).

## Architecture & Data Flow

```
┌─────────────────────────────────────────────────────────────┐
│             HTTP Request (Bearer <jwt_token>)               │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────┐
│                  Fiber Auth Middleware                      │
│     - Extracts 'Authorization: Bearer <token>'              │
│     - Validates JWT signature with JWT_SECRET               │
│     - Stores userID in Fiber Context (c.Locals("userID"))   │
└──────────────────────────────┬──────────────────────────────┘
                               │
            ┌──────────────────┴──────────────────┐
            ▼                                     ▼
┌─────────────────────────┐             ┌───────────────────┐
│ Valid Token             │             │ Missing / Invalid │
│ Proceed to Handler      │             │ Return 401        │
└─────────────────────────┘             └───────────────────┘
```

## Directory Structure Additions

```
bossabox-backend-challenge/
├── internal/
│   ├── auth/
│   │   ├── user.go                # User domain struct & Register/Login DTOs
│   │   ├── repository.go          # UserRepository interface + PostgreSQL impl
│   │   └── jwt.go                 # Token generation & validation helpers
│   ├── handler/
│   │   ├── auth.go                # Fiber handlers for POST /auth/register & POST /auth/login
│   │   └── tools.go               # Updated with JWT security annotations
│   └── middleware/
│       └── auth.go                # Fiber JWT validation middleware
└── migrations/
    └── 002_create_users_table.sql # SQL migration script for users table
```

## Decisions

### Decision 1: `golang-jwt/jwt/v5` for Token Management
* **Rationale**: Standard, widely audited Go library for JWT processing with support for custom claims (`sub`, `email`, `exp`).

### Decision 2: `bcrypt` Password Hashing
* **Rationale**: Cryptographically secure, salted hashing algorithm resistant to rainbow table and brute-force attacks.

### Decision 3: Middleware-Based Protection
* **Rationale**: Decouples authentication logic from HTTP route handlers, ensuring reusable security enforcement across routes.

## Risks / Trade-offs

- [JWT Secret Exposure] → Enforce `JWT_SECRET` environment variable with fallback key for local dev environments.
