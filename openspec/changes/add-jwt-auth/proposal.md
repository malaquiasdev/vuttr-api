## Why

Secure the VUTTR backend API by introducing user registration, login, and JWT-based authentication to protect write and delete operations (`POST /tools` and `DELETE /tools/:id`). Resolves GitHub Issue [#1](https://github.com/malaquiasdev/bossabox-backend-challenge/issues/1).

## What Changes

- Create a `users` table migration script (`migrations/002_create_users_table.sql`).
- Implement user registration endpoint `POST /auth/register`.
- Implement user login endpoint `POST /auth/login` returning signed JWT access tokens.
- Add Fiber authentication middleware to validate `Authorization: Bearer <token>` on protected routes.
- **BREAKING**: Require valid JWT token for `POST /tools` and `DELETE /tools/:id` requests (unauthenticated requests will receive `401 Unauthorized`).

## Capabilities

### New Capabilities
- `user-auth`: User account registration, bcrypt password hashing, login authentication, and JWT token issuance.

### Modified Capabilities
- `vuttr-tools`: Require valid JWT Bearer authentication token for creating (`POST /tools`) and deleting (`DELETE /tools/:id`) tool records.

## Impact

- Adds `users` table to PostgreSQL database.
- Introduces `github.com/golang-jwt/jwt/v5` and `golang.org/x/crypto/bcrypt` dependencies.
- Exposes new authentication routes `POST /auth/register` and `POST /auth/login`.
- Restricts write and delete operations on `/tools` to authenticated users.
