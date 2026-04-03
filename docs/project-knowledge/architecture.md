---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan3-agent-management.md"
---

# Architecture

## Pattern Overview

**Overall:** DDD + Clean Architecture, vertically sliced by bounded context

**Key Characteristics:**
- Four-layer architecture per bounded context: Domain → Application → Infrastructure → Interface
- CQRS: commands through domain model, queries through QueryRepository returning DTOs
- Module assembly via `go.uber.org/fx` dependency injection
- Bounded contexts are fully isolated (no cross-context imports)

## System Overview

Fireman is an enterprise internal Agent platform. The backend is a Go API server providing REST endpoints for user authentication, environment variable management, plugin management, and agent management. Each bounded context (`user`, `envvar`, `plugin`, `agent`) is self-contained with its own domain model, application handlers, infrastructure implementations, and HTTP interface. Shared infrastructure (config, database, HTTP server) lives in `internal/pkg/`.

## Layers

**Domain:**
- Purpose: Pure business logic, aggregates, value objects, events, repository interfaces
- Contains: Aggregate roots, value objects, domain errors, event types, write repository interface
- Location: `internal/<context>/domain/`
- Depends on: stdlib only (+ uuid, mediator for ID gen and events)
- Used by: Application layer only

**Application:**
- Purpose: Orchestrates domain operations, defines read-side interfaces
- Contains: Command/query structs, command handlers, QueryRepository interface, DTOs, TokenService/Encryptor interfaces
- Location: `internal/<context>/application/`
- Depends on: Domain layer only
- Used by: Interface layer

**Infrastructure:**
- Purpose: Implements application-layer interfaces using external systems
- Contains: xorm data objects, repository impls, JWT service, AES encryptor
- Location: `internal/<context>/infrastructure/`
- Depends on: Application + Domain layers, xorm, jwt, crypto
- Used by: fx module assembly only

**Interface:**
- Purpose: HTTP handlers, request/response mapping
- Contains: chi route handlers, error mapping, request structs
- Location: `internal/<context>/interfaces/http/`
- Depends on: Application layer, httpsrv helpers
- Used by: fx module assembly only

**Shared Infrastructure (`internal/pkg/`):**
- `config/` — YAML config loader
- `database/` — xorm engine factory, Timestamp type (bigint ms)
- `httpsrv/` — chi server, response envelope, middleware, JWT auth middleware

## Data Flow

**HTTP Request (e.g., Register User):**
1. `cmd/server/main.go` starts fx app → chi router serves on `:8080`
2. `internal/pkg/httpsrv/middleware.go` — Logger → Recovery → RequestID → SecurityHeaders
3. `internal/user/interfaces/http/handler.go` — decode request, validate fields
4. `internal/user/application/handler.go` — check duplicates, create domain aggregate, persist, emit events, generate token
5. `internal/user/domain/user.go` — `NewUser()` enforces invariants, emits `EventUserRegistered`
6. `internal/user/infrastructure/persistence/repository.go` — `Save()`: Version==0 inserts, Version>0 updates with optimistic lock
7. Response via `httpsrv.JSON()` using unified envelope `{data, error, pagination, meta}`

**State Management:**
- MySQL for persistent state (via xorm)
- No in-memory state; stateless request handling

## Entry Points

**HTTP Server:**
- Location: [`cmd/server/main.go`]
- Triggers: Process start
- Responsibilities: Load config, wire fx app (database engine, HTTP server, user module, envvar module, plugin module, agent module), run

## Error Handling

**Strategy:** Domain errors bubble up through application layer as typed sentinels; interface layer maps them to HTTP status codes

**Patterns:**
- Domain errors: `errors.New(...)` sentinels in `domain/error.go`
- Infrastructure errors: wrapped with `github.com/samber/oops`
- Interface layer: `mapXxxError()` switch on `errors.Is()` → specific HTTP codes
- `ErrForbidden` maps to 404 NOT_FOUND (prevents resource enumeration)

## Cross-Cutting Concerns

**Logging:** `log/slog` structured logging (stdlib)
**Validation:** Domain layer enforces invariants at construction; HTTP layer validates required fields
**Authentication:** JWT HS256 via `AuthRequired` middleware in `httpsrv/auth.go`; validates signing method explicitly

## Key Design Decisions

- Repository `Save()` covers both insert (version==0) and update (version>0) — no separate Insert/Update
- Soft delete via `deleted_at bigint` column; unique indexes include `deleted_at` to allow re-use after soft delete
- EnvVar values stored as plaintext in domain; AES-GCM encryption is an infrastructure concern only
- QueryRepository defined in application layer (not domain) — CQRS read path bypasses domain model
