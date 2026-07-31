# Capability: user-auth

## Purpose

Manages user account registration, password hashing, authentication, and JWT access token issuance for securing VUTTR API endpoints.

## Requirements

### Requirement: User Registration
The API SHALL expose an endpoint `POST /auth/register` allowing new users to create an account with email and password.

#### Scenario: Successfully register a new user
- **WHEN** client sends a `POST /auth/register` request with valid JSON containing unique `email` and `password` (minimum 6 characters)
- **THEN** system SHALL hash the password with bcrypt, persist the user in PostgreSQL, and return status code `201 Created` with `id` and `email`.

#### Scenario: Register with duplicate email
- **WHEN** client sends a `POST /auth/register` request with an email that already exists in the database
- **THEN** system SHALL return status code `409 Conflict` with error message `"email already registered"`.

### Requirement: User Login & Token Issuance
The API SHALL expose an endpoint `POST /auth/login` to authenticate users and return a signed JWT access token.

#### Scenario: Successful login
- **WHEN** client sends a `POST /auth/login` request with matching `email` and `password`
- **THEN** system SHALL return status code `200 OK` with JSON object `{ "token": "<jwt_string>" }` valid for 24 hours.

#### Scenario: Login with invalid credentials
- **WHEN** client sends a `POST /auth/login` request with non-existent email or incorrect password
- **THEN** system SHALL return status code `401 Unauthorized` with error message `"invalid email or password"`.
