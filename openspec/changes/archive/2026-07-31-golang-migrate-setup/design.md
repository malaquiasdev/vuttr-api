## Context

See `proposal.md` for motivation. Manual Docker init scripts are insufficient for production deployments; versioned migrations via `golang-migrate` guarantee schema consistency across all environments, resolving GitHub Issue [#6](https://github.com/malaquiasdev/vuttr-api/issues/6).

## Goals / Non-Goals

**Goals:**
- Format migration scripts: `000001_create_tools_table.up.sql`, `000001_create_tools_table.down.sql`, `000002_create_users_table.up.sql`, `000002_create_users_table.down.sql`.
- Programmatically execute `m.Up()` using `golang-migrate/v4` with postgres driver and `file://migrations` file source.
- Handle `migrate.ErrNoChange` cleanly as a non-error state.

## Decisions

### Decision 1: `golang-migrate/v4` Integration in `cmd/api/main.go`
* **Rationale**: Running migrations before HTTP listener initialization ensures zero schema mismatch errors during API execution.

## Risks / Trade-offs

- [Migration Path Resolution in Container] → `Dockerfile` already copies `./migrations` to `/app/migrations`, allowing `file://migrations` to resolve both locally and in Docker.
