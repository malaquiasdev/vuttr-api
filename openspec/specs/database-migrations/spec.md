# Capability: database-migrations

## Purpose

Automates versioned database migrations on server boot using `golang-migrate/v4`.

## Requirements

### Requirement: Automatic Startup Migrations
The API SHALL execute all pending database migration files from the `migrations/` directory on application startup.

#### Scenario: Successfully apply pending migrations
- **WHEN** server initializes and connects to PostgreSQL
- **THEN** system SHALL apply all pending `.up.sql` migrations and log migration version progress without error.

#### Scenario: Halt boot on migration failure
- **WHEN** a database migration contains an invalid SQL statement or schema conflict
- **THEN** system SHALL halt application startup, log the exact migration error, and exit with status code `1`.
