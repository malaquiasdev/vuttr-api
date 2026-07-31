## 1. Migration File Standardizing & Dependencies

- [x] 1.1 Add `github.com/golang-migrate/migrate/v4` dependency with `postgres` and `file` drivers.
- [x] 1.2 Rename/refactor migration files in `migrations/` to standard `.up.sql` and `.down.sql` versioned filenames.
- [x] 1.3 Update `docker-compose.yml` to simplify `db` service configuration.

## 2. Programmatic Migration Execution

- [x] 2.1 Implement automatic `migrate.Up()` execution in `cmd/api/main.go`.

## 3. Testing & Verification

- [x] 3.1 Run `make test` and verify test suite passes cleanly.
- [x] 3.2 Execute `docker compose up --build -d` and verify migrations run on startup.
