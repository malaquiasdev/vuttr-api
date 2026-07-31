## Why

Protect the entire API from brute-force attacks, high concurrency abuse, and cross-origin resource sharing risks by configuring global rate limiting and explicit CORS headers. Resolves GitHub Issue [#4](https://github.com/malaquiasdev/vuttr-api/issues/4).

## What Changes

- Add global Fiber Rate Limiter middleware (100 requests/minute per IP) across all endpoints.
- Configure explicit CORS middleware (`AllowOrigins`, `AllowHeaders`, `AllowMethods`).
- Keep strict rate limiting (10 requests/minute per IP) on authentication endpoints (`/auth/login`, `/auth/register`).

## Capabilities

### New Capabilities
<!-- None -->

### Modified Capabilities
- `owasp-security`: Expand rate limiting to include global API rate limits (100 req/min) and explicit CORS origin policies.

## Impact

- All API endpoints reject traffic exceeding 100 requests per minute with status code `429 Too Many Requests`.
- Browsers receive explicit CORS headers (`Access-Control-Allow-Origin`, `Access-Control-Allow-Headers`).
