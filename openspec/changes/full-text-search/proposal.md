## Why

Enable full-text search capability across registered tool fields (`title`, `description`, and `tags`) via `GET /tools?q=query_term`. Resolves GitHub Issue [#2](https://github.com/malaquiasdev/vuttr-api/issues/2).

## What Changes

- Add `q` query parameter support to `GET /tools?q=search_query`.
- Implement full-text search SQL queries in PostgreSQL repository using `ILIKE` pattern matching across `title`, `description`, and array elements of `tags`.
- Support combined or standalone query parameters (`?tag=` and `?q=`).

## Capabilities

### New Capabilities
<!-- None -->

### Modified Capabilities
- `vuttr-tools`: Add full-text search requirement for `GET /tools?q=<query_term>`.

## Impact

- Extends `GET /tools` endpoint with optional `q` query parameter.
- Updates repository interface and PostgreSQL queries.
- Updates Swaggo annotations for Swagger documentation.
