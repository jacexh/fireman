---
last_updated: 2026-04-03
updated_by: superpowers-memory:rebuild
triggered_by_plan: "none"
---

# Technology Stack

## Backend

| 类别 | 技术 | 版本/说明 |
|------|------|-----------|
| 语言 | Go | 1.25.5 |
| 路由 | chi | v5 |
| ORM | xorm | MySQL driver |
| 依赖注入 | uber/fx | Module 模式 |
| 认证 | JWT HS256 | `golang-jwt/jwt/v5`，24h 过期 |
| 密码 | bcrypt | `golang.org/x/crypto` |
| 加密 | AES-256-GCM | 随机 nonce，env var 值加密 |
| ID 生成 | UUIDv7 | `github.com/google/uuid` |
| gRPC | protobuf | `google.golang.org/grpc` |
| WebSocket | gorilla/websocket | connWriter 互斥锁并发保护 |
| K8s | client-go | Pod/PVC 生命周期管理 |
| 日志 | slog | 标准库 |

## Frontend

| 类别 | 技术 | 版本/说明 |
|------|------|-----------|
| 框架 | React | 19.2.4 |
| 语言 | TypeScript | 5.x, `erasableSyntaxOnly: true` |
| 构建 | Vite | 8.0.3, 开发端口 3000 |
| 路由 | React Router | 7.14.0 |
| 数据获取 | TanStack React Query | 5.96.1 |
| 状态管理 | Zustand | 5.0.12, persist middleware |
| 样式 | Tailwind CSS | 4.2.2 + Vite plugin |
| 组件库 | Base-UI | 1.3.0 (unstyled) + shadcn 4.1.2 |
| 图标 | Lucide React | 1.7.0 |
| 主题 | next-themes | 0.4.6 |
| Toast | Sonner | 2.0.7 |

**TypeScript 约束**: `erasableSyntaxOnly: true` — 禁止 `enum` 关键字（用 `const + type` 模式），禁止构造函数参数属性。

## 数据库

| 项目 | 值 |
|------|-----|
| 引擎 | MySQL |
| 字符集 | utf8mb4 |
| 主键 | varchar(36) UUIDv7 |
| 时间戳 | bigint 毫秒 |
| 软删除 | deleted_at bigint (0=活跃) |
| 乐观锁 | version 字段 (xorm `version` tag) |
| 表数 | 10 (user, env_variable, plugin, plugin_version, agent, agent_version, agent_version_plugin, task, task_plugin, message) |

## 基础设施

| 项目 | 说明 |
|------|------|
| 容器 | Docker (两阶段构建: Go alpine + Node 22 alpine) |
| 编排 | Kubernetes (Pod + PVC) |
| Runner 镜像 | `fireman/runner:latest` (Node 22 + Claude Code CLI + runner binary) |
| gRPC 端口 | 50051 |
| 存储类 | standard, 10Gi |
| API 代理 | Vite dev proxy `/api` → `localhost:8080` |

## 未实现

- Redis 缓存
- S3/OSS 文件归档
