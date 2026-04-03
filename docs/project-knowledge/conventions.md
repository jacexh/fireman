---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan5-pod-runner.md"
---

# Conventions

## Architecture Rules (Hard Constraints)

- **Domain layer has zero internal project imports** — only stdlib + uuid/mediator
- **`database/sql` must not appear in application or domain layers** — infrastructure wraps all DB errors before returning
- **Repository `Save()` covers insert AND update** — Version==0 means new (insert + set version=1); Version>0 means update with optimistic lock check
- **QueryRepository is defined in `application/` layer** — not in `domain/`; it returns DTOs, not domain entities
- **Encryptor/TokenService interfaces live in `application/`** — infrastructure implements them
- **No cross-bounded-context imports** — `internal/user`, `internal/envvar`, `internal/plugin`, `internal/agent` never import each other (exception: BootstrapFetcher in task infrastructure queries other contexts' tables read-only, see ADR-011)
- **Domain timestamps use `time.Time`** — converter layer handles `time.Time` ↔ `database.Timestamp` conversion

## Database Standards

- **PKs:** `varchar(36)` UUIDv7
- **Timestamps:** `bigint` milliseconds (via `database.Timestamp` type)
- **Every table has:** `id`, `version` (optimistic lock), `created_at`, `updated_at`, `deleted_at`
- **Soft delete:** `deleted_at = 0` means active; all queries filter `WHERE deleted_at = 0`
- **Unique indexes include `deleted_at`** to allow re-use of values after soft delete (e.g., `UNIQUE KEY uniq_email (email, deleted_at)`)
- **Charset:** `utf8mb4` everywhere
- **Binary data:** `varbinary` not `varchar` (e.g., `password_hash varbinary(255)`)

## REST API Standards

- **URL format:** kebab-case (`/api/v1/env-vars`, not `/envVars`)
- **Response envelope:** Always `{data, error, pagination, meta}` — use `httpsrv.JSON()`, `httpsrv.JSONError()`, `httpsrv.JSONList()`
- **JSON field names:** camelCase (`userId`, `maskedValue`, `requestId`)
- **HTTP status codes:** 201 Created for POST, 204 No Content for DELETE/PUT success, 409 Conflict for duplicates, 422 for validation failures
- **ErrForbidden → 404** (not 403) to prevent resource enumeration

## Error Handling

- **Domain errors:** Plain `errors.New()` sentinels in `domain/error.go`
- **Infrastructure errors:** Wrapped with `github.com/samber/oops`
- **Interface layer:** `mapXxxError()` function per bounded context, uses `errors.Is()` switch
- **Application errors:** Plain `errors.New()` sentinels (ErrEmailAlreadyExists, ErrKeyAlreadyExists, etc.)

## Go Patterns

- **Compile-time interface checks:** `var _ domain.Repository = (*userRepository)(nil)`
- **fx module per bounded context:** `var Module = fx.Module("domain.xxx", ...)` in `internal/<context>/<context>.go`
- **Config:** `TokenExpiry` stored as `string` in config YAML, parsed via `GetTokenExpiry() time.Duration`
- **Middleware order in chi:** Logger (outermost) → Recovery → RequestID → SecurityHeaders (innermost)

## Testing

- **TDD required** for domain and application layers
- **Unit tests** use in-package mocks (no external mock frameworks)
- **Mock errors** for "not found": use a local `errNotFound = errors.New("not found")` — never use wrong domain sentinels
- **Build verification:** Every task ends with `go build ./...`
- **Test command:** `go test ./...`

## Workflow

- Plans in `docs/superpowers/plans/`; specs in `docs/superpowers/specs/`
- Knowledge base in `docs/project-knowledge/`
- Worktrees in `.worktrees/` (gitignored)
- Feature branches: `feature/plan<N>-<name>`
- `go mod tidy` after adding any dependency
