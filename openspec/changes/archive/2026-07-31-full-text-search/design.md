## Context

See `proposal.md` for motivation. Users need the ability to search for keywords across tool titles, descriptions, and tags using `GET /tools?q=query_term`, resolving GitHub Issue [#2](https://github.com/malaquiasdev/vuttr-api/issues/2).

## Goals / Non-Goals

**Goals:**
- Update `Repository.List(ctx, tag, search)` signature to accept `search` parameter.
- Implement case-insensitive search across `title`, `description`, and `tags` using PostgreSQL `ILIKE` and array unnesting (`title ILIKE %q% OR description ILIKE %q% OR EXISTS (SELECT 1 FROM unnest(tags) tag_elem WHERE tag_elem ILIKE %q%)`).
- Update Fiber handler `ListTools` to extract `q` query string parameter (`c.Query("q")`).
- Update Swaggo documentation annotations (`@Param q query string false "Global search term"`).

**Non-Goals:**
- External search engine clusters (Elasticsearch/Meilisearch).

## Decisions

### Decision 1: SQL `ILIKE` with `pgx` Parameterization
* **Rationale**: Direct PostgreSQL parameterized query handles substring matching across title, description, and array tags safely without SQL injection risk.

## Risks / Trade-offs

- [Performance on Large Datasets] → For datasets up to 100k rows, PostgreSQL `ILIKE` with indexes provides sub-10ms response times.
