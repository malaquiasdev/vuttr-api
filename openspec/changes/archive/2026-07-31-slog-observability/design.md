## Context

See `proposal.md` for motivation. Observability requires structured JSON logging (`log/slog`), request ID context tracing, and Prometheus metrics exposition, resolving GitHub Issue [#3](https://github.com/malaquiasdev/vuttr-api/issues/3).

## Goals / Non-Goals

**Goals:**
- Configure `slog.New(slog.NewJSONHandler(os.Stdout, nil))` as global logger.
- Add Fiber `requestid` middleware (`github.com/gofiber/fiber/v2/middleware/requestid`).
- Implement custom Fiber middleware emitting `slog` JSON logs for each HTTP request with status, latency, method, path, and request_id.
- Expose `GET /metrics` using `github.com/gofiber/adaptor/v2` and `github.com/prometheus/client_golang/prometheus/promhttp`.

## Decisions

### Decision 1: Go Standard `log/slog`
* **Rationale**: Native, zero-dependency Go 1.21+ structured logging package with high-performance JSON formatting.

### Decision 2: `prometheus/client_golang` with `promhttp`
* **Rationale**: Industry standard Prometheus metrics collector.

## Risks / Trade-offs

- [Log Overhead in High-Throughput Scenarios] → `slog` JSON handler performs minimal allocations and outputs directly to buffered stdout.
