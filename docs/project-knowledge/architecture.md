---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan6-marketplace.md"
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

Fireman is an enterprise internal Agent platform. The system has two binaries: (1) an **API Server** providing REST + WebSocket endpoints for user auth, env var, plugin, agent, task, and marketplace management; (2) a **Pod Runner** binary that runs as PID 1 inside K8s pods, managing a Claude Code subprocess via gRPC bidirectional streaming.

Each bounded context (`user`, `envvar`, `plugin`, `agent`, `task`, `marketplace`) is self-contained with its own domain model, application handlers, infrastructure implementations, and HTTP/WS interface. The `runner` context (`internal/runner/`) is a separate binary. Shared infrastructure (config, database, HTTP server, K8s client) lives in `internal/pkg/`.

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
- Purpose: HTTP/WS handlers, request/response mapping
- Contains: chi route handlers, WebSocket handlers, error mapping, request structs
- Location: `internal/<context>/interfaces/http/` and `internal/<context>/interfaces/ws/`
- Depends on: Application layer, httpsrv helpers
- Used by: fx module assembly only

**Shared Infrastructure (`internal/pkg/`):**
- `config/` — YAML config loader
- `database/` — xorm engine factory, Timestamp type (bigint ms)
- `httpsrv/` — chi server, response envelope, middleware, JWT auth middleware
- `k8s/` — Kubernetes client factory, PodManager, PVCManager

## Data Flow

**HTTP Request (e.g., Register User):**
1. `cmd/server/main.go` starts fx app → chi router serves on `:8080`
2. `internal/pkg/httpsrv/middleware.go` — Logger → Recovery → RequestID → SecurityHeaders
3. `internal/user/interfaces/http/handler.go` — decode request, validate fields
4. `internal/user/application/handler.go` — check duplicates, create domain aggregate, persist, emit events, generate token
5. `internal/user/domain/user.go` — `NewUser()` enforces invariants, emits `EventUserRegistered`
6. `internal/user/infrastructure/persistence/repository.go` — `Save()`: Version==0 inserts, Version>0 updates with optimistic lock
7. Response via `httpsrv.JSON()` using unified envelope `{data, error, pagination, meta}`

**Task Execution (WebSocket → gRPC → Runner → CC):**
1. Client connects via WebSocket to `/api/v1/tasks/{id}/ws`
2. WS handler validates task ownership, gets runner pod address from orchestrator
3. Handler dials Runner pod via gRPC, sends `StartSession` with bootstrap data (system prompt, plugins, env vars, conversation history)
4. Runner receives `StartSession`, writes plugin files to disk, starts Claude Code subprocess with `--json` flag
5. Bidirectional bridge: WS ↔ gRPC stream ↔ CC stdin/stdout
6. CC JSON events parsed by Runner, converted to gRPC responses, relayed to WS client

**State Management:**
- MySQL for persistent state (via xorm)
- K8s pods for ephemeral compute (Runner + Claude Code)
- PVCs for persistent task workspaces

## Entry Points

**API Server:**
- Location: [`cmd/server/main.go`]
- Triggers: Process start
- Responsibilities: Load config, wire fx app (database engine, HTTP server, K8s client, user/envvar/plugin/agent/task modules), run

**Runner Binary:**
- Location: [`cmd/runner/main.go`]
- Triggers: K8s pod start (PID 1)
- Responsibilities: Start gRPC server, register RunnerService, manage CC subprocess lifecycle
- Config via env vars: `RUNNER_GRPC_ADDR`, `RUNNER_CC_BINARY`, `RUNNER_WORK_DIR`, `RUNNER_PLUGINS_DIR`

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
