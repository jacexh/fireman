---
last_updated: 2026-04-03
updated_by: superpowers-memory:rebuild
triggered_by_plan: "none"
---

# Architecture

## Pattern Overview

DDD + Clean Architecture with Vertical Slicing。每个限界上下文独立为 `internal/{context}/` 目录，内含四层：

```
internal/{context}/
  domain/         ← 聚合根、实体、值对象、领域事件、仓储接口
  application/    ← 应用服务（Command/Query Handler）
  infrastructure/ ← 仓储实现、外部集成
  interfaces/     ← HTTP/WS 处理器
  {context}.go    ← fx.Module 注册
```

## 系统组成

两个二进制：

| 二进制 | 入口 | 职责 |
|--------|------|------|
| **API Server** | `cmd/server/main.go` | REST/WS 前端通信 + 资源管理 + K8s 编排 |
| **Pod Runner** | `cmd/runner/main.go` | gRPC 服务 + Claude Code 子进程管理（运行在 K8s Pod 内） |

依赖注入: `go.uber.org/fx`，每个限界上下文导出 `Module` 变量。

## 限界上下文 — 聚合根级详解

### 1. User (`internal/user/`)

**聚合根: `User`** (`domain/user.go`)
- 字段: ID, Username, Email, PasswordHash, Version, CreatedAt, UpdatedAt
- 方法: `NewUser()`, `PublishEvent()`
- 值对象: `Email`（SMTP 校验）, `HashedPassword`（bcrypt）
- 领域事件: `EventUserRegistered`
- 仓储: `Repository { Get(id), GetByEmail(email), Save(user) }`

**应用层** (`application/`)
- `CommandRegisterUserHandler` — 注册（email/username 唯一性校验）
- `CommandLoginHandler` — 登录（密码验证 + JWT 签发）
- 外部依赖: `TokenService`（JWT 生成）, `QueryRepository`（唯一性查询）

**接口层**: POST `/api/v1/auth/register`, POST `/api/v1/auth/login`

---

### 2. EnvVar (`internal/envvar/`)

**聚合根: `EnvVariable`** (`domain/envvar.go`)
- 字段: ID, UserID, Key, Value（明文）, Scope, Version, CreatedAt, UpdatedAt
- 方法: `NewEnvVariable()`, `UpdateValue()`, `UpdateScope()`
- 值对象: `Scope`（int: 0=Global, 1=PerTask）
- 无领域事件
- 仓储: `Repository { Get(id), Save(ev), Delete(id) }`

**应用层** (`application/`)
- `CommandCreateEnvVarHandler` — 创建（用户维度 key 唯一性校验）
- `CommandUpdateEnvVarHandler` — 更新 value & scope（所有权校验）
- `CommandDeleteEnvVarHandler` — 删除
- `QueryListEnvVarsHandler` — 列表查询

**基础设施层**: `crypto/` — AES-256-GCM 加密（持久化层加密存储）

**接口层**: CRUD on `/api/v1/env-vars`

---

### 3. Plugin (`internal/plugin/`)

**聚合根: `Plugin`** (`domain/plugin.go`)
- 字段: ID, UserID, Name, Description, Type, Visibility, PublishedAt, Version
- 方法: `NewPlugin()`, `UpdateInfo()`, `Publish()`, `Unpublish()`
- 值对象: `PluginType`（int8: 0=Skill, 1=Hook, 2=Command, 3=Rule）, `Visibility`（int8: 0=Private, 1=Public）
- 领域事件: `EventPluginPublished`（仅首次发布触发）
- 仓储: `Repository { Get(id), Save(plugin), Delete(id) }`

**实体: `PluginVersion`** (`domain/plugin_version.go`)
- 字段: ID, PluginID, VersionNumber（顺序递增）, Content（不可变）
- 方法: `NewPluginVersion()`
- 仓储: `PluginVersionRepository { Save(pv), CountByPluginID(id) }`

**应用层**: Plugin CRUD + Version 创建 + Visibility 切换

**接口层**: CRUD + versions + visibility on `/api/v1/plugins`

---

### 4. Agent (`internal/agent/`)

**聚合根: `Agent`** (`domain/agent.go`)
- 字段: ID, UserID, Name, Description, Icon, Visibility, PublishedAt, Version
- 方法: `NewAgent()`, `UpdateInfo()`, `Publish()`, `Unpublish()`
- 领域事件: `EventAgentPublished`（仅首次发布触发）
- 仓储: `Repository { Get(id), Save(agent), Delete(id) }`

**实体: `AgentVersion`** (`domain/agent_version.go`)
- 字段: ID, AgentID, VersionNumber, SystemPrompt, PluginVersionIDs[]
- 不可变内容快照，顺序版本号
- 仓储: `AgentVersionRepository { Save(av), CountByAgentID(id) }`

**应用层**: Agent CRUD + Version 创建（含系统提示词 + 插件绑定）+ Visibility 切换

**接口层**: CRUD + versions + visibility on `/api/v1/agents`

---

### 5. Task (`internal/task/`)

**聚合根: `Task`** (`domain/task.go`)
- 字段: ID, UserID, AgentVersionID, Name, Status, PodName, VolumeName, PluginVersionIDs[], ExpiresAt, Version
- 状态机: Pending(0) → Running(1) → Paused(2)/Completed(3)/Expired(4)
- 方法: `NewTask()`, `Start(podName, volumeName)`, `Pause()`, `Resume()`, `Stop()`, `Expire()`
- 领域事件: `EventTaskCreated`
- 仓储: `Repository { Get(id), Save(task), Delete(id) }`

**实体: `Message`** (`domain/message.go`)
- 字段: ID, TaskID, Role, Content, Metadata, CreatedAt
- 值对象: `Role`（int8: 0=User, 1=Assistant, 2=System）
- 仅追加模式（append-only，无软删除）
- 仓储: `MessageRepository { Save(msg) }`

**应用层** (`application/`)
- `CommandCreateTaskHandler` — 创建任务（默认过期时间来自配置）
- `CommandStartTaskHandler` — 启动任务（K8s Pod/PVC 配给 + Bootstrap 数据获取）
- `CommandPauseTaskHandler` — 暂停（回收 Pod，保留 PVC）
- `CommandResumeTaskHandler` — 恢复（重新配给 Pod）
- `CommandStopTaskHandler` — 停止（清理所有资源）
- `CommandDeleteTaskHandler` — 删除任务及 K8s 资源
- 外部依赖: `Orchestrator`（K8s 编排）, `BootstrapFetcher`（跨上下文数据获取）

**基础设施层**:
- `orchestration/k8s.go` — K8sOrchestrator（Pod/PVC 生命周期管理）
- `orchestration/fetcher.go` — BootstrapFetcher（跨 plugin/agent/envvar 上下文读取，ADR-011 例外）
- `runnerclient/client.go` — gRPC 客户端（连接 Runner Pod 的双向流）
- `persistence/` — TaskRepository, MessageRepository

**接口层**:
- HTTP: CRUD + 生命周期控制 + 消息查询 on `/api/v1/tasks`
- **WebSocket**: `/api/v1/tasks/{id}/ws` — 浏览器 ↔ gRPC Runner 双向桥接
  - `connWriter` 互斥锁保护并发写入
  - JWT via query parameter（浏览器 WS API 无法发送 Authorization header）
  - 自动持久化 assistant 消息到 MessageRepository

---

### 6. Marketplace (`internal/marketplace/`)

**聚合根: `Installation`** (`domain/installation.go`)
- 字段: ID, UserID, ResourceType, ResourceID, VersionID, Version, CreatedAt, UpdatedAt
- 值对象: `ResourceType`（int8: 0=Plugin, 1=Agent）
- 方法: `NewInstallation()`, `Upgrade(newVersionID)`
- 无领域事件
- 仓储: `Repository { GetByUserAndResource(userID, resourceType, resourceID), Save(inst), Delete(id) }`

**应用层**:
- Install/Uninstall Plugin/Agent（安装幂等：重复安装 = 版本升级，ADR-015）
- 外部依赖: `ResourceValidator`（跨上下文校验 plugin/agent 存在性）

**接口层**: Browse + Install/Uninstall on `/api/v1/marketplace/`

---

## 数据流

### REST 请求
```
HTTP Request → chi middleware (auth/logging/recovery)
  → Handler (interfaces/http) → Application Handler (application/)
    → Domain Logic (domain/) → Repository Interface
      → xorm Implementation (infrastructure/persistence/)
```

### Task 会话流（WebSocket ↔ gRPC）
```
Browser ↔ WebSocket (/api/v1/tasks/{id}/ws)
  ↔ connWriter (mutex-protected writes)
    ↔ gRPC bidirectional stream (RunnerService.Session)
      ↔ Runner Pod (Claude Code subprocess stdin/stdout)
```

### 跨上下文通信
- **BootstrapFetcher** (`task/infrastructure/orchestration/fetcher.go`): Task → Plugin + Agent + EnvVar 数据读取
- **ResourceValidator** (`marketplace/infrastructure/`): Marketplace → Plugin + Agent 存在性校验
- 仅通过基础设施层实现，领域层无跨上下文依赖

## 共享基础设施 (`internal/pkg/`)

| 包 | 职责 |
|---|------|
| `config/` | YAML 配置加载（ServerConfig, DatabaseConfig, AuthConfig, EncryptionConfig, TaskConfig, KubernetesConfig） |
| `database/` | xorm 引擎 + 连接池 + Timestamp 辅助 |
| `httpsrv/` | chi 路由 + JWT 中间件 + 响应辅助（JSON/JSONError/JSONList） |
| `k8s/` | K8s client-go 封装（PodManager, PVCManager） |

## gRPC 协议 (`api/proto/runner.proto`)

**Service**: `RunnerService.Session` (bidirectional stream)

| SessionRequest 类型 | 说明 |
|---------------------|------|
| StartSession | task_id + system_prompt + conversation_history + plugins |
| UserMessage | content |
| PermissionResponse | request_id + allowed |
| Interrupt | 中断当前操作 |

| SessionResponse 类型 | 说明 |
|----------------------|------|
| AssistantText | content + streaming flag |
| ToolUse | tool + input + status |
| ToolResult | tool + output + status |
| PermissionRequest | request_id + tool + command |
| FileChanged | path + action |
| SessionStatus | status + message |
