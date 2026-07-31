# Capability: owasp-security

## Purpose

Enforces OWASP Top 10 security standards, HTTP security headers, authentication rate limiting, and dependency vulnerability auditing.

## Requirements

### Requirement: Security Response Headers
The API SHALL include standard security HTTP response headers on every API response.

#### Scenario: Verify security headers present in responses
- **WHEN** client sends any HTTP request to the API
- **THEN** response headers SHALL contain `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, and `X-XSS-Protection: 1; mode=block`.

### Requirement: Rate Limiting on Auth Endpoints
The API SHALL limit client request rates on sensitive authentication endpoints `/auth/login` and `/auth/register`.

#### Scenario: Exceeding auth endpoint rate limit
- **WHEN** client sends more than 10 requests within a 1-minute window to `/auth/login` or `/auth/register`
- **THEN** system SHALL return status code `429 Too Many Requests` with error message `"rate limit exceeded"`.

### Requirement: Dependency Vulnerability Audit
The build workflow SHALL support automated vulnerability audits of all Go module dependencies using `govulncheck`.

#### Scenario: Running vulnerability audit command
- **WHEN** developer runs `make audit`
- **THEN** system SHALL execute `govulncheck ./...` and report any known CVE vulnerabilities in third-party packages.
