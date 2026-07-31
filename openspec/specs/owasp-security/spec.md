# Capability: owasp-security

## Purpose

Enforces OWASP Top 10 security standards, HTTP security headers, CORS policies, multi-tiered rate limiting, and dependency vulnerability auditing.

## Requirements

### Requirement: Security Response Headers
The API SHALL include standard security HTTP response headers on every API response.

#### Scenario: Verify security headers present in responses
- **WHEN** client sends any HTTP request to the API
- **THEN** response headers SHALL contain `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, and `X-XSS-Protection: 1; mode=block`.

### Requirement: Rate Limiting on Auth & Global Endpoints
The API SHALL limit client request rates on sensitive authentication endpoints `/auth/login` and `/auth/register` (max 10 requests per minute) as well as globally across all endpoints (max 100 requests per minute).

#### Scenario: Exceeding auth endpoint rate limit
- **WHEN** client sends more than 10 requests within a 1-minute window to `/auth/login` or `/auth/register`
- **THEN** system SHALL return status code `429 Too Many Requests` with error message `"rate limit exceeded"`.

#### Scenario: Exceeding global API rate limit
- **WHEN** client sends more than 100 requests within a 1-minute window to any API endpoint
- **THEN** system SHALL return status code `429 Too Many Requests` with error message `"rate limit exceeded"`.

### Requirement: CORS Policy Headers
The API SHALL include configurable CORS response headers to support safe cross-origin requests.

#### Scenario: Preflight OPTIONS request
- **WHEN** browser sends an `OPTIONS` preflight request with `Origin` header
- **THEN** system SHALL return status code `204 No Content` or `200 OK` with `Access-Control-Allow-Origin` and `Access-Control-Allow-Methods` headers.

### Requirement: Dependency Vulnerability Audit
The build workflow SHALL support automated vulnerability audits of all Go module dependencies using `govulncheck`.

#### Scenario: Running vulnerability audit command
- **WHEN** developer runs `make audit`
- **THEN** system SHALL execute `govulncheck ./...` and report any known CVE vulnerabilities in third-party packages.
