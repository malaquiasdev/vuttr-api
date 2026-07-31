## Context

See `proposal.md` for motivation. Protecting the API from brute-force attacks and cross-origin security issues requires global rate limiting and CORS configuration, resolving GitHub Issue [#4](https://github.com/malaquiasdev/vuttr-api/issues/4).

## Goals / Non-Goals

**Goals:**
- Configure global `limiter.New(limiter.Config{Max: 100, Expiration: 1 * time.Minute})` applied to all routes in `cmd/api/main.go`.
- Configure `cors.New(cors.Config{AllowOrigins: "*", AllowHeaders: "Origin, Content-Type, Accept, Authorization", AllowMethods: "GET, POST, HEAD, PUT, DELETE, OPTIONS"})`.

## Decisions

### Decision 1: Two-Tiered Rate Limiter Strategy
* **Tier 1 (Global)**: 100 req/min limit on all endpoints to prevent general DoS/scraping.
* **Tier 2 (Auth)**: 10 req/min limit on `/auth/register` and `/auth/login` to prevent credential brute-forcing.

## Risks / Trade-offs

- [In-Memory State Multi-Instance Limitations] → In-memory rate limiting works for single-node deployments. If scaled to multi-region cluster, Redis store can be backed in future.
