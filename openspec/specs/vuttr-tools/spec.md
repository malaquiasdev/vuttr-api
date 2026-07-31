# Capability: vuttr-tools

## Purpose

Provides backend management for developer tools, including listing tools, filtering by tags, full-text search (`?q=`), creating new entries, and removing existing tools with OpenAPI documentation.

## Requirements

### Requirement: List and Search tools
The API SHALL expose an endpoint `GET /tools` that returns an array of registered tools stored in the database, with support for tag filtering (`?tag=`) and full-text search (`?q=`).

#### Scenario: Successfully list all tools
- **WHEN** client sends a `GET /tools` request without query parameters
- **THEN** system SHALL return status code `200 OK` and a JSON array containing all tool records with `id`, `title`, `link`, `description`, and `tags`.

#### Scenario: Filter tools with matching tag
- **WHEN** client sends a `GET /tools?tag=node` request
- **THEN** system SHALL return status code `200 OK` and a JSON array containing only tools that contain `"node"` in their `tags` list.

#### Scenario: Full-text search matching tools
- **WHEN** client sends a `GET /tools?q=notion` request
- **THEN** system SHALL return status code `200 OK` and a JSON array containing tools where `"notion"` appears (case-insensitively) in `title`, `description`, or `tags`.

#### Scenario: Full-text search with no matches
- **WHEN** client sends a `GET /tools?q=nonexistentterm` request
- **THEN** system SHALL return status code `200 OK` and an empty JSON array `[]`.

### Requirement: Create a new tool
The API SHALL expose a protected endpoint `POST /tools` requiring valid JWT Bearer token authentication to create a new tool entry in the repository.

#### Scenario: Create tool with valid payload and token
- **WHEN** client sends a `POST /tools` request with a valid JSON payload and a valid `Authorization: Bearer <jwt_token>` header
- **THEN** system SHALL persist the record in PostgreSQL and return status code `201 Created` with the created tool object including generated `id`.

#### Scenario: Create tool without authentication token
- **WHEN** client sends a `POST /tools` request without a valid `Authorization: Bearer <jwt_token>` header
- **THEN** system SHALL return status code `401 Unauthorized`.

#### Scenario: Create tool with invalid payload
- **WHEN** client sends an authenticated `POST /tools` request missing required fields or containing invalid data types
- **THEN** system SHALL return status code `400 Bad Request` with error details.

### Requirement: Delete a tool by ID
The API SHALL expose a protected endpoint `DELETE /tools/:id` requiring valid JWT Bearer token authentication to remove a tool entry by its unique identifier.

#### Scenario: Delete existing tool with valid token
- **WHEN** client sends a `DELETE /tools/:id` request with an existing tool ID and a valid `Authorization: Bearer <jwt_token>` header
- **THEN** system SHALL remove the tool from PostgreSQL and return status code `204 No Content`.

#### Scenario: Delete tool without authentication token
- **WHEN** client sends a `DELETE /tools/:id` request without a valid `Authorization: Bearer <jwt_token>` header
- **THEN** system SHALL return status code `401 Unauthorized`.

#### Scenario: Delete non-existing tool
- **WHEN** client sends an authenticated `DELETE /tools/:id` request with a non-existent tool ID
- **THEN** system SHALL return status code `404 Not Found`.

### Requirement: Interactive OpenAPI Documentation
The API SHALL expose interactive Swagger UI documentation at `/api-docs`.

#### Scenario: Access Swagger documentation
- **WHEN** client navigates to `/api-docs`
- **THEN** system SHALL serve the Swagger UI interface documenting all API routes and schemas.
