## Why

Automate versioned database migrations on application startup using `golang-migrate`, ensuring reproducible database schemas across environments. Resolves GitHub Issue [#6](https://github.com/malaquiasdev/vuttr-api/issues/6).

## What Changes

- Integrate `github.com/golang-migrate/migrate/v4` with postgres driver and file source.
- Standardize migration files in `migrations/` with `.up.sql` and `.down.sql` extensions.
- Run pending database migrations automatically on server boot inside `cmd/api/main.go`.
- Remove manual Docker initdb mounts in `docker-compose.yml` in favor of programmatic migrations.

## Capabilities

### New Capabilities
- `database-migrations`: Programmatic, versioned SQL migrations using `golang-migrate/v4`.

### Modified Capabilities
<!-- None -->

## Impact

- Database schema is automatically updated on container startup.
- Application halts gracefully if a migration fails during boot.
