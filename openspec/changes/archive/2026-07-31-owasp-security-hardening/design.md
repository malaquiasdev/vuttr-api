## Context

See `proposal.md` for motivation. This change hardens `vuttr-api` against OWASP Top 10 (2025) vulnerabilities by configuring security headers, CORS, rate limiting on authentication routes, and dependency vulnerability scanning, resolving GitHub Issue [#7](https://github.com/malaquiasdev/vuttr-api/issues/7).

## Goals / Non-Goals

**Goals:**
- Add Fiber middleware for Security Headers (`github.com/gofiber/fiber/v2/middleware/helmet`).
- Add Fiber middleware for CORS (`github.com/gofiber/fiber/v2/middleware/cors`).
- Add Fiber Rate Limiter middleware (`github.com/gofiber/fiber/v2/middleware/limiter`) to `/auth/login` and `/auth/register`.
- Add `make audit` target in `Makefile` running `govulncheck`.

**Non-Goals:**
- Custom Web Application Firewall (WAF) integration.

## Decisions

### Decision 1: `@gofiber/fiber/v2/middleware/helmet`
* **Rationale**: Automatically sets standard security headers (`X-Frame-Options`, `X-Content-Type-Options`, `X-XSS-Protection`) without custom header management overhead.

### Decision 2: `@gofiber/fiber/v2/middleware/limiter`
* **Rationale**: Native Fiber sliding-window rate limiting middleware with zero external dependencies (in-memory bucket store).

### Decision 3: `govulncheck` Integration
* **Rationale**: Official Go vulnerability scanner analyzing call graphs for known CVEs.

## Risks / Trade-offs

- [Rate Limit False Positives in Load Tests] → Configure high threshold for general endpoints while keeping strict limits on `/auth/login`.
