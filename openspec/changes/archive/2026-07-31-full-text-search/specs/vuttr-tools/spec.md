## MODIFIED Requirements

### Requirement: List all tools
The API SHALL expose an endpoint `GET /tools` that returns an array of all registered tools stored in the database, with support for filtering by tag (`?tag=`) and full-text search (`?q=`).

#### Scenario: Full-text search matching tools
- **WHEN** client sends a `GET /tools?q=notion` request
- **THEN** system SHALL return status code `200 OK` and a JSON array containing tools where `"notion"` appears (case-insensitively) in `title`, `description`, or `tags`.

#### Scenario: Full-text search with no matches
- **WHEN** client sends a `GET /tools?q=nonexistentterm` request
- **THEN** system SHALL return status code `200 OK` and an empty JSON array `[]`.
