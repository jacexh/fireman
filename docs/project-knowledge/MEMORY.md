---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan2-plugin-management.md"
---

# Project Knowledge Index

- [architecture.md](architecture.md) — System overview, module structure, data flow
  Key points: DDD+Clean Architecture vertically sliced by bounded context (user, envvar, plugin); Save() covers insert+update via version field; QueryRepository in application layer returns DTOs (CQRS)

- [tech-stack.md](tech-stack.md) — Languages, frameworks, key dependencies
  Key points: Go 1.25.5, chi router, xorm ORM, fx DI, JWT HS256, AES-256-GCM, bcrypt, UUIDv7

- [features.md](features.md) — Implemented features, in-progress work
  Key points: User auth (register/login/JWT) + EnvVar CRUD (AES-encrypted) + Plugin CRUD with versioning complete; Plans 3-7 (agent, task, runner, marketplace, frontend) pending

- [conventions.md](conventions.md) — Coding standards, architecture rules, workflow
  Key points: Domain uses time.Time (converter handles DB timestamps); unique indexes include deleted_at; database/sql forbidden in application layer

- [decisions.md](decisions.md) — ADR log, known issues
  Key points: ADR-008 domain uses time.Time not database.Timestamp; ADR-009 Plugin two-aggregate design (Plugin + PluginVersion); no graceful HTTP shutdown (deferred)
