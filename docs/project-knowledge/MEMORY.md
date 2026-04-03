---
last_updated: 2026-04-03
updated_by: superpowers-memory:rebuild
triggered_by_plan: "none"
---

# Project Knowledge Index

- [architecture.md](architecture.md) — DDD 架构，6 个限界上下文，聚合根级详解
  Key: User/EnvVariable/Plugin/Agent/Task/Installation 聚合根; WS↔gRPC↔CC 双向流; BootstrapFetcher 跨上下文

- [tech-stack.md](tech-stack.md) — 技术栈: Go + React + K8s
  Key: Go 1.25.5 chi+xorm+fx; React 19 Vite+TanStack Query+Zustand; erasableSyntaxOnly=true; Base-UI(非Radix)

- [features.md](features.md) — Plans 1-8 全部已实现
  Key: 8 个 Plan 全部完成; 未实现: Redis 缓存, S3 归档, 过期自动清理

- [conventions.md](conventions.md) — 编码规范和架构约束
  Key: domain 零依赖; Save() version 语义; enum→const+type; DialogTrigger 用 render prop

- [decisions.md](decisions.md) — 17 条 ADR
  Key: ADR-011 BootstrapFetcher 例外; ADR-016 WS JWT query param; ADR-017 connWriter 互斥锁
