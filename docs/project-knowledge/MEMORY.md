---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan1-backend-foundation.md"
---

# Project Knowledge Index

- [architecture.md](architecture.md) — System overview, module structure, data flow
  Key points: DDD+Clean Architecture vertically sliced by bounded context; Save() covers insert+update via version field; QueryRepository in application layer returns DTOs (CQRS)

- [tech-stack.md](tech-stack.md) — Languages, frameworks, key dependencies
  Key points: Go 1.25.5, chi router, xorm ORM, fx DI, JWT HS256, AES-256-GCM, bcrypt, UUIDv7

- [features.md](features.md) — Implemented features, in-progress work
  Key points: User auth (register/login/JWT) + EnvVar CRUD (AES-encrypted) complete; Plans 2-7 (plugin, agent, task, runner, marketplace, frontend) pending

- [conventions.md](conventions.md) — Coding standards, architecture rules, workflow
  Key points: Unique indexes include deleted_at for soft-delete reuse; database/sql forbidden in application layer; JWT auth middleware validates signing method (no alg:none)

- [decisions.md](decisions.md) — ADR log, known issues
  Key points: ADR-005 soft delete with bigint; ADR-006 AES-GCM nonce-per-value; no graceful HTTP shutdown (known deferred issue)
