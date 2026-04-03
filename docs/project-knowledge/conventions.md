---
last_updated: 2026-04-03
updated_by: superpowers-memory:rebuild
triggered_by_plan: "none"
---

# Conventions

## 架构规则

1. **领域层零外部依赖**: domain/ 仅依赖 stdlib + uuid + mediator，禁止导入 database/sql 或其他内部包
2. **仓储 `Save()` 语义**: version==0 → insert, version>0 → update（ADR-002）
3. **QueryRepository 定义在 application 层**: 与命令仓储分离（CQRS，ADR-003）
4. **禁止跨限界上下文导入**: 例外仅 BootstrapFetcher 和 ResourceValidator（通过基础设施层实现，ADR-011/014）
5. **领域时间用 `time.Time`**: 持久化层负责 ↔ bigint 毫秒转换（ADR-008）
6. **软删除**: 所有表使用 `deleted_at bigint`，0 表示活跃（ADR-005）
7. **乐观锁**: xorm `version` tag 自动递增

## 数据库标准

- 主键: `varchar(36)` UUIDv7
- 时间戳: `bigint` 毫秒
- 每张表必须有: id, version, created_at, updated_at, deleted_at
- 唯一索引包含 deleted_at（允许软删除后重建同名记录）
- 例外: message 表无 deleted_at（append-only）

## REST API 标准

- URL: kebab-case（`/api/v1/env-vars`）
- 响应信封: `{ data, error, pagination, meta }`
- JSON 字段: camelCase
- 状态码: 201 Created, 204 No Content, 409 Conflict, 422 Validation
- `ErrForbidden` → 404（防止枚举攻击）

## 前端标准

- TypeScript `erasableSyntaxOnly: true`:
  - 禁止 `enum` 关键字 → 用 `const + type` 模式
  - 禁止构造函数参数属性 → 显式字段声明 + 手动赋值
- 组件库: Base-UI (非 Radix UI):
  - `DialogTrigger` 用 `render` prop（非 `asChild`）
  - `Select.onValueChange` 返回 `string | null`，需 null guard
- Exhaustive switch: 用 `void (item as never)` 而非声明未使用变量
- API hooks 使用 TanStack React Query，mutation 后 `invalidateQueries`
- 状态持久化: Zustand persist middleware（auth store → localStorage）

## 测试

- TDD 用于 domain + application 层
- 单元测试使用 in-package mocks
- 验证命令: `go test ./...`, `go build ./...`, `npm run build`

## Git 提交

- 格式: `type(scope): message`
- type: feat, fix, refactor, docs, test
- scope: 限界上下文名（task, web, plugin 等）
