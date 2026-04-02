---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan1-backend-foundation.md"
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

## In Progress / Planned (from spec `docs/superpowers/specs/2026-04-03-fireman-platform-design.md`)

- **Plan 2:** Plugin management (Skill, Hook, Command, Rule types; versioned)
- **Plan 3:** Agent management (system prompt + plugin bindings; versioned)
- **Plan 4:** Task & Sandbox management (K8s Pod lifecycle, pause/resume)
- **Plan 5:** Pod Runner (Go binary as PID 1; forks Claude Code; gRPC bidirectional stream)
- **Plan 6:** Marketplace (public Agent/Plugin discovery, install)
- **Plan 7:** React frontend (Manus-style dual-pane: chat + workspace)

## Database Schema (implemented)

- `user` table: id (uuid), username, email, password_hash (varbinary), version, timestamps, deleted_at
- `env_variable` table: id, user_id, key_name, encrypted_value, scope (tinyint), version, timestamps, deleted_at
- Unique indexes include `deleted_at` to support soft-delete + re-use pattern
