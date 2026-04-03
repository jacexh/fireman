---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan6-marketplace.md"
---

# Project Knowledge Index

- [architecture.md](architecture.md) — System overview, module structure, data flow
  Key points: DDD+Clean Architecture; two binaries (API Server + Runner); 6 bounded contexts (user/envvar/plugin/agent/task/marketplace); WS↔gRPC↔CC bidirectional streaming

- [tech-stack.md](tech-stack.md) — Languages, frameworks, key dependencies
  Key points: Go 1.25.5, chi router, xorm ORM, fx DI, gRPC+protobuf, gorilla/websocket, client-go, Claude Code CLI `--json` mode

- [features.md](features.md) — Implemented features, in-progress work
  Key points: Plans 1-6 complete (user auth, envvar, plugin, agent, task+runner, marketplace); Plan 7 (frontend) pending

- [conventions.md](conventions.md) — Coding standards, architecture rules, workflow
  Key points: Domain uses time.Time; unique indexes include deleted_at; no cross-context imports (exception: BootstrapFetcher ADR-011, marketplace query repo ADR-014)

- [decisions.md](decisions.md) — ADR log (15 ADRs), known issues
  Key points: ADR-014 marketplace as separate bounded context with cross-context infra reads; ADR-015 install is idempotent (re-install upgrades version); Pagination.Total added for offset-based listings
