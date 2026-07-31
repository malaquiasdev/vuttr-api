# Capability: ci-cd

## Purpose

Automates testing, security auditing, and container build validation on GitHub Actions CI.

## Requirements

### Requirement: Automated CI Workflow
The repository SHALL execute a GitHub Actions workflow on every push to `main` and on all pull requests.

#### Scenario: Running automated tests and security audits
- **WHEN** developer pushes a commit or opens a pull request
- **THEN** GitHub Actions SHALL execute `go test -v -race ./...`, `govulncheck ./...`, and `docker build .` to ensure zero regressions.

#### Scenario: Failing CI on test failure
- **WHEN** any automated test fails or security vulnerability is detected
- **THEN** GitHub Actions SHALL mark the workflow run as failed and block pull request merging.
