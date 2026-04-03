---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan7-frontend-foundation.md"
---

# Features

## Implemented (Plan 1 — Backend Foundation)

### User Authentication
- **POST /api/v1/auth/register** — Register user (username, email, password)
  - Validates email format, password ≥ 8 chars, non-empty username
  - Checks duplicate email and username before insert
  - Returns JWT token on success
- **POST /api/v1/auth/login** — Login with email + password
  - Returns JWT token (HS256, 24h default expiry)
- Passwords: bcrypt hashed, stored as `varbinary(255)`
- Domain events: `EventUserRegistered` emitted on registration

### Environment Variable Management (JWT-protected)
- **GET /api/v1/env-vars** — List user's env vars (values masked)
- **POST /api/v1/env-vars** — Create env var (key, value, scope: 0=global/1=per-task)
- **PUT /api/v1/env-vars/{id}** — Update value and/or scope
- **DELETE /api/v1/env-vars/{id}** — Soft-delete env var
- Values: AES-256-GCM encrypted at rest, masked (first 4 chars + ••••••••) in list responses
- Authorization: Only owner can update/delete (403 → 404 to prevent enumeration)

### Shared Infrastructure
- **GET /health** — Health check endpoint (no auth)
- Unified response envelope: `{data, error, pagination, meta}` with camelCase JSON
- Middleware: Logger → Recovery → RequestID (UUIDv7) → SecurityHeaders (X-Content-Type-Options, X-Frame-Options, Cache-Control)
- JWT auth middleware validates HS256 signing method explicitly (rejects alg:none attacks)

## Implemented (Plan 2 — Plugin Management)

### Plugin CRUD (JWT-protected)
- **GET /api/v1/plugins** — List user's plugins (cursor-based pagination)
- **POST /api/v1/plugins** — Create plugin (name, description, type: 0=skill/1=hook/2=command/3=rule)
- **GET /api/v1/plugins/{id}** — Get plugin detail
- **PUT /api/v1/plugins/{id}** — Update name/description
- **DELETE /api/v1/plugins/{id}** — Soft-delete plugin
- **PUT /api/v1/plugins/{id}/visibility** — Toggle private (0) / public (1)
- Visibility: private by default; `Publish()` sets `published_at` on first call only
- Authorization: Only owner can modify (ErrNotOwner → 404 to prevent enumeration)
- Domain event: `EventPluginPublished` emitted on first publish

### Plugin Version Management (JWT-protected)
- **POST /api/v1/plugins/{id}/versions** — Create new version (immutable content snapshot)
- **GET /api/v1/plugins/{id}/versions** — List all versions (ordered by version_number ASC)
- Version number: auto-incremented per plugin (count existing + 1)
- Content: Markdown for skill/command/rule, shell for hook

## Implemented (Plan 3 — Agent Management)

### Agent CRUD (JWT-protected)
- **GET /api/v1/agents** — List user's agents (cursor-based pagination)
- **POST /api/v1/agents** — Create agent (name, description, icon)
- **GET /api/v1/agents/{id}** — Get agent detail
- **PUT /api/v1/agents/{id}** — Update name/description/icon
- **DELETE /api/v1/agents/{id}** — Soft-delete agent
- **PUT /api/v1/agents/{id}/visibility** — Toggle private (0) / public (1)
- Visibility: private by default; `Publish()` sets `published_at` on first call only
- Authorization: Only owner can modify (ErrNotOwner → 404 to prevent enumeration)
- Domain event: `EventAgentPublished` emitted on first publish

### Agent Version Management (JWT-protected)
- **POST /api/v1/agents/{id}/versions** — Create new version (system prompt + plugin bindings)
- **GET /api/v1/agents/{id}/versions** — List all versions (ordered by version_number ASC)
- Version number: auto-incremented per agent (count existing + 1)
- Plugin bindings: stored in `agent_version_plugin` junction table; loaded per version in list query
- Version content (system prompt) is immutable once created

### Database Schema (agent context)
- `agent` table: id, user_id, name, description, icon, visibility, published_at, version, timestamps, deleted_at
- `agent_version` table: id, agent_id, version_number, system_prompt, version, timestamps, deleted_at
- `agent_version_plugin` table: id, agent_version_id, plugin_version_id, created_at (junction, no soft delete)

## Implemented (Plan 4 — Task Management)

### Task CRUD (JWT-protected)
- **GET /api/v1/tasks** — List user's tasks (cursor-based pagination)
- **POST /api/v1/tasks** — Create task (name, agent_version_id, plugin_version_ids)
- **GET /api/v1/tasks/{id}** — Get task detail
- **DELETE /api/v1/tasks/{id}** — Soft-delete task
- **POST /api/v1/tasks/{id}/start** — Start task (provisions K8s pod)
- **POST /api/v1/tasks/{id}/pause** — Pause task (deprovisions pod, preserves PVC)
- **POST /api/v1/tasks/{id}/resume** — Resume task (reprovisions pod)
- **POST /api/v1/tasks/{id}/stop** — Stop task (deprovisions pod)
- Task state machine: Created → Running → Paused → Running / Stopped; Created → Stopped
- Messages: persisted per task with role (user/assistant) and content

### Task Messages
- **GET /api/v1/tasks/{id}/messages** — List task messages (cursor-based pagination)
- Messages persisted during WebSocket sessions (user input + assistant responses)

## Implemented (Plan 5 — Pod Runner)

### Runner Binary (`cmd/runner/main.go`)
- Go binary running as PID 1 inside K8s pods
- Manages Claude Code subprocess lifecycle (fork, stdin/stdout piping, SIGINT/SIGKILL)
- Parses CC `--json` event stream (assistant, tool_use, tool_result, permission_request, file_changed)
- gRPC `RunnerService.Session` — bidirectional streaming RPC

### K8s Orchestration
- Pod provisioning: creates PVC + Pod with runner image, waits for ready
- Pod deprovisioning: deletes pod (PVC preserved for resume)
- Full cleanup: deletes both pod and PVC
- Orchestrator interface in application layer; K8s implementation in infrastructure

### WebSocket Handler
- **WS /api/v1/tasks/{id}/ws** — Real-time bridge between frontend and Runner
- Validates task ownership + running status before upgrade
- Bridges WS ↔ gRPC stream with message type translation
- Sends bootstrap data (system prompt, plugins, env vars) via gRPC StartSession
- Persists user and assistant messages to database

### Cross-Context Bootstrap
- BootstrapFetcher queries across bounded contexts (agent_version, plugin_version, env_variable)
- Decrypts env var values using AES-256-GCM (matching existing envvar pattern)
- Assembles system prompt, plugin content, and env vars for Runner startup

### Protobuf/gRPC
- Service definition: `api/proto/runner.proto`
- Generated code: `api/runnerpb/`
- Makefile target: `make proto`

### Runner Dockerfile
- Two-stage build: Go 1.25.5 alpine → Node 22 alpine
- Installs Claude Code CLI + copies runner binary

## Implemented (Plan 6 — Marketplace)

### Marketplace (JWT-protected)
- **GET /api/v1/marketplace/plugins** — List public plugins (search, type filter, sort by install count, offset+limit pagination)
- **GET /api/v1/marketplace/plugins/:id** — Plugin detail (versions list, install count, installed status for requesting user)
- **POST /api/v1/marketplace/plugins/:id/install** — Install plugin at specific version (idempotent — upgrades if already installed)
- **DELETE /api/v1/marketplace/plugins/:id/install** — Uninstall plugin
- **GET /api/v1/marketplace/agents** — List public agents (search, sort by install count)
- **GET /api/v1/marketplace/agents/:id** — Agent detail (versions list, install count, installed status)
- **POST /api/v1/marketplace/agents/:id/install** — Install agent at specific version (idempotent upgrade)
- **DELETE /api/v1/marketplace/agents/:id/install** — Uninstall agent

### Installation Domain
- `Installation` aggregate: tracks user→plugin/agent version reference (not a copy)
- Install locks to a specific version; re-calling install with new version upgrades
- `Pagination.Total` added to `httpsrv.Pagination` for offset-based pagination

### Cross-Context Marketplace Queries
- Marketplace query repository reads `plugin`, `plugin_version`, `agent`, `agent_version`, `installation` tables via raw SQL
- Install count computed via LEFT JOIN subquery
- "Installed" badge computed per-user via LEFT JOIN on installation table

## Implemented (Plan 7 — Frontend Foundation)

### React SPA (`web/`)
- Vite + React 19 + TypeScript project with Tailwind CSS v4 + shadcn/ui components
- API client layer (`web/src/lib/api-client.ts`) — typed fetch wrapper, auto JWT injection from Zustand auth store, unified error handling via `ApiClientError`
- Zustand auth store with localStorage persistence; AuthGuard route component

### Pages Implemented
- **Login / Register** — email+password forms with error display
- **Plugin Management** — list (cursor pagination), create/edit form, detail page with inline version creation
- **Agent Management** — list, create/edit, detail with version creation (system prompt + plugin bindings)
- **Task List** — cursor-paginated table with lifecycle controls (start/pause/resume/stop), create dialog (agent version ID + optional plugins)
- **Marketplace** — tab-based Plugins/Agents browsing with search, type filter, offset pagination, install/uninstall, version picker
- **Settings (Env Vars)** — CRUD table with masked values, scope selector, inline add form
- **Sidebar Layout** — persistent nav (Tasks, Agents, Plugins, Marketplace, Settings) with active state highlighting

### Routing
- React Router v7 with nested routes under AuthGuard + AppLayout
- Vite dev proxy: `/api` → `localhost:8080` (no CORS needed in dev)

## In Progress / Planned
- **Plan 8:** Task conversation page (WebSocket streaming, dual-pane chat + workspace)

## Database Schema (implemented)

- `user` table: id (uuid), username, email, password_hash (varbinary), version, timestamps, deleted_at
- `env_variable` table: id, user_id, key_name, encrypted_value, scope (tinyint), version, timestamps, deleted_at
- `plugin` table: id, user_id, name, description, type (tinyint), visibility (tinyint), published_at, version, timestamps, deleted_at
- `plugin_version` table: id, plugin_id, version_number, content (text), version, timestamps, deleted_at
- Unique indexes include `deleted_at` to support soft-delete + re-use pattern
