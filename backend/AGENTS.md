# Repository Guidelines

## Project Structure & Module Organization
`cmd/server` contains the main API server, and `cmd/jwtgen` holds small CLI tooling. Core backend code lives under `internal/`: `handler` for HTTP entrypoints, `service` for business logic, `repository` for persistence, `server`/`middleware` for routing, and `pkg`/`util` for shared helpers. Ent ORM code is generated into `ent/`; edit schemas in `ent/schema/` and regenerate instead of hand-editing generated files. SQL migrations live in `migrations/`, fallback data in `resources/model-pricing/`, and local runtime config is `config.yaml`.

## Build, Test, and Development Commands
Use Go `1.26.2`, matching `go.mod` and CI.

- `make build` builds `bin/server` with version ldflags.
- `go run ./cmd/server` starts the backend in development mode.
- `make generate` regenerates Ent and Wire output after schema or DI changes.
- `make test-unit` runs unit-tagged tests.
- `make test-integration` runs integration tests; Docker is required because tests use Testcontainers for PostgreSQL and Redis.
- `go test -tags=e2e -v -timeout=300s ./internal/integration/...` runs local e2e coverage.
- `golangci-lint run ./...` runs the enforced lint suite.

## Coding Style & Naming Conventions
Follow standard Go formatting with `gofmt`; CI also enforces `errcheck`, `gosec`, `govet`, `staticcheck`, and `unused` via `.golangci.yml`. Use Go naming defaults: exported identifiers in PascalCase, internal helpers in camelCase, and tests in `*_test.go` with `TestXxx`. Prefer `any` over `interface{}`. Keep architectural boundaries intact: `internal/service` and `internal/handler` must not import `internal/repository`.

## Testing Guidelines
Add focused tests beside the code you change. Use plain `go test ./...` for broad checks, but tagged runs are the project standard for CI: `unit`, `integration`, and `e2e`. Integration tests should remain deterministic and container-friendly. No explicit coverage percentage is defined; the expectation is new behavior ships with tests and does not regress existing tagged suites.

## Commit & Pull Request Guidelines
Git history is not available in this checkout, but repository docs use Conventional Commit-style prefixes such as `feat(db): add your change` and `chore: update pnpm-lock.yaml`; follow that pattern. Keep PRs narrow, describe behavior changes, list config or migration impacts, and include the commands you ran (`make test-unit`, `make test-integration`, `golangci-lint run ./...`).

## Security & Migration Notes
Create `config.yaml` from `../deploy/config.example.yaml` and never commit real secrets. Treat applied migrations as immutable. Name new migrations `NNN_description.sql`; use `*_notx.sql` only for `CREATE/DROP INDEX CONCURRENTLY`.
