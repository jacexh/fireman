---
last_updated: 2026-04-03
updated_by: superpowers-memory:update
triggered_by_plan: "2026-04-03-plan5-pod-runner.md"
---

# Project Knowledge Index

- [architecture.md](architecture.md) — System overview, module structure, data flow
  Key points: DDD+Clean Architecture; two binaries (API Server + Runner); WS↔gRPC↔CC bidirectional streaming; K8s Pod/PVC lifecycle via shared `internal/pkg/k8s/`

- [tech-stack.md](tech-stack.md) — Languages, frameworks, key dependencies
  Key points: Go 1.25.5, chi router, xorm ORM, fx DI, gRPC+protobuf, gorilla/websocket, client-go, Claude Code CLI `--json` mode

- [features.md](features.md) — Implemented features, in-progress work
  Key points: Plans 1-5 complete (user auth, envvar, plugin, agent, task+runner); Plan 6 (marketplace) and Plan 7 (frontend) pending

- [conventions.md](conventions.md) — Coding standards, architecture rules, workflow
  Key points: Domain uses time.Time; unique indexes include deleted_at; no cross-context imports (exception: BootstrapFetcher ADR-011)

- [decisions.md](decisions.md) — ADR log (13 ADRs), known issues
  Key points: ADR-011 cross-context BootstrapFetcher; ADR-012 plugins via gRPC not PVC; ADR-013 synchronous pod provisioning; no graceful shutdown (deferred)
