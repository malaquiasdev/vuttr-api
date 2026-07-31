## Why

Harden the VUTTR backend API against common security risks aligned with OWASP Top 10 (2025) standards. Resolves GitHub Issue [#7](https://github.com/malaquiasdev/vuttr-api/issues/7).

## What Changes

- Add security headers middleware (CORS, Helmet security headers: `X-Frame-Options`, `X-Content-Type-Options`, `X-XSS-Protection`, `Content-Security-Policy`).
- Restrict Fiber server HTTP header exposures.
- Add rate limiting middleware to prevent brute-force attacks on `/auth/login` and `/auth/register`.
- Add automated dependency vulnerability scanning (`govulncheck`) to Makefile and Makefile CI tasks.

## Capabilities

### New Capabilities
- `owasp-security`: OWASP Top 10 security hardening, security response headers, rate limiting, and dependency vulnerability audits.

### Modified Capabilities
<!-- None -->

## Impact

- Adds security headers to all HTTP responses.
- Enforces rate limits on authentication endpoints (`429 Too Many Requests` when exceeded).
- Integrates `govulncheck` into dev build workflows (`make audit`).
