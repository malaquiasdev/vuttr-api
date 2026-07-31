## MODIFIED Requirements

### Requirement: Rate Limiting on Auth Endpoints
The API SHALL limit client request rates on sensitive authentication endpoints `/auth/login` and `/auth/register` (max 10 requests per minute) as well as globally across all endpoints (max 100 requests per minute).

#### Scenario: Exceeding global API rate limit
- **WHEN** client sends more than 100 requests within a 1-minute window to any API endpoint
- **THEN** system SHALL return status code `429 Too Many Requests` with error message `"rate limit exceeded"`.

### Requirement: CORS Policy Headers
The API SHALL include configurable CORS response headers to support safe cross-origin requests.

#### Scenario: Preflight OPTIONS request
- **WHEN** browser sends an `OPTIONS` preflight request with `Origin` header
- **THEN** system SHALL return status code `204 No Content` or `200 OK` with `Access-Control-Allow-Origin` and `Access-Control-Allow-Methods` headers.
