## Context

See `proposal.md` for motivation. Continuous Integration guarantees code quality and prevents regressions across pull requests, resolving GitHub Issue [#5](https://github.com/malaquiasdev/vuttr-api/issues/5).

## Goals / Non-Goals

**Goals:**
- Create `.github/workflows/ci.yml`.
- Configure `actions/setup-go@v5` with Go 1.23.
- Run `go test -v -race ./...`.
- Run `govulncheck ./...`.
- Run `docker build -t vuttr-api:latest .`.

## Decisions

### Decision 1: Combined Test, Audit, and Docker Build Matrix
* **Rationale**: Single workflow file `.github/workflows/ci.yml` keeps CI configuration simple and fast to run (under 2 minutes).

## Risks / Trade-offs

- [Go Version Alignment] → Match `go.mod` version (Go 1.23+).
