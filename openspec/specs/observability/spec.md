# Capability: observability

## Purpose

Provides structured JSON logging using Go `log/slog`, request ID tracking context, and Prometheus metrics exposition.

## Requirements

### Requirement: Structured JSON Logging
The API SHALL log HTTP request details and internal errors in structured JSON format using Go `log/slog`.

#### Scenario: Verify structured JSON log format
- **WHEN** API handles an HTTP request
- **THEN** system SHALL emit a JSON log line containing `time`, `level`, `msg`, `status`, `method`, `path`, `latency`, and `request_id`.

### Requirement: Request ID Tracking
The API SHALL generate or propagate a unique `X-Request-ID` header on every request context.

#### Scenario: Request ID header generation
- **WHEN** client sends an HTTP request
- **THEN** response headers SHALL contain `X-Request-ID` with a unique UUID/ID value.

### Requirement: Prometheus Metrics Endpoint
The API SHALL expose standard HTTP metrics at `GET /metrics` for Prometheus scraping.

#### Scenario: Scraping Prometheus metrics
- **WHEN** client sends a `GET /metrics` request
- **THEN** system SHALL return status code `200 OK` with `text/plain` Prometheus metrics including request counts and latencies.
