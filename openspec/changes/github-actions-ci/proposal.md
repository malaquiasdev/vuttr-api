## Why

Automate code quality, security audits, unit testing, and Docker build validation on every push and pull request via GitHub Actions CI pipeline. Resolves GitHub Issue [#5](https://github.com/malaquiasdev/vuttr-api/issues/5).

## What Changes

- Create `.github/workflows/ci.yml` GitHub Actions workflow pipeline.
- Configure job steps for Go setup (Go 1.23+), dependency caching, `make test` (race detector), `make audit` (`govulncheck`), and Docker build verification.

## Capabilities

### New Capabilities
- `ci-cd`: Automated GitHub Actions continuous integration pipeline for testing, security audits, and Docker builds.

### Modified Capabilities
<!-- None -->

## Impact

- Every commit and pull request is automatically validated against all tests, security vulnerability audits, and Docker build steps before merge.
