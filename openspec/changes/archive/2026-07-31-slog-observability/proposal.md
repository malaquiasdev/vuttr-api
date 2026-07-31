## Why

Align logging and observability with Go standard library `log/slog` structured JSON logging, request tracing, and Prometheus metrics endpoint. Resolves GitHub Issue [#3](https://github.com/malaquiasdev/vuttr-api/issues/3).

## What Changes

- Replace basic Fiber logger with `log/slog` structured JSON logging middleware emitting timestamp, level, status, method, path, latency, and client IP.
- Add request ID middleware (`requestid`) attaching unique trace IDs to Fiber context and HTTP response headers (`X-Request-ID`).
- Add Prometheus metrics middleware (`github.com/ansrivas/fiberprometheus/v2` or `prometheus/client_golang`) exposing metrics at `GET /metrics`.

## Capabilities

### New Capabilities
- `observability`: Structured JSON logging (`log/slog`), request ID tracking headers, and Prometheus HTTP metrics exposition (`GET /metrics`).

### Modified Capabilities
<!-- None -->

## Impact

- All HTTP requests log structured JSON output to stdout.
- Adds `X-Request-ID` header to all HTTP responses.
- Exposes `GET /metrics` endpoint for Prometheus scraping.
