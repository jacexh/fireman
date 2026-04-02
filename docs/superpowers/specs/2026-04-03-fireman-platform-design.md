# Fireman - 企业内部 Agent 平台设计文档

## 1. 产品定位

企业内部 Agent 平台，面向开发工程师，通过 Web 界面与 AI Agent 进行对话式交互，在独立沙箱中完成编码、脚本生成、工具构建等开发任务。交互体验类似 Manus。

## 2. 核心概念

### 2.1 Plugin（插件）

对标 Claude Code 的插件体系，为 Agent 提供扩展能力。包含四种类型：

- **Skill**：Markdown 文件，定义 Agent 在特定场景下的行为指导
- **Hook**：在特定事件（工具调用前后等）自动执行的 shell 命令
- **Command**：用户通过 `/command-name` 触发的自定义操作
- **Rule**：始终生效的行为约束

插件有版本管理（PluginVersion），每次修改发布新版本。可设为 private（自用）或 public（发布到市场）。

### 2.2 Agent

静态配置模板，定义了 AI Agent 的角色和能力：

- System Prompt（角色指令）
- 绑定的插件列表（指定版本）
- 描述、图标等元信息

Agent 有版本管理（AgentVersion），每个 AgentVersion 绑定一组特定的 PluginVersion。可发布到市场供其他用户使用。

### 2.3 Task（任务）

用户与 Agent 交互的会话单元：

- 由用户选择 AgentVersion + 可选额外 PluginVersion 创建
- 每个任务运行在独立的沙箱容器中
- 任务锁定创建时的 AgentVersion 和 PluginVersion，后续修改不影响已创建任务
- 工作区为空白目录
- 支持暂停和恢复，设最长保留期限，过期后回收资源

### 2.4 环境变量

用户自行管理的 key-value 配置（如 `ANTHROPIC_API_KEY`、`GITHUB_TOKEN`），加密存储在平台中，任务创建时注入沙箱容器。通过环境变量控制 LLM 模型选择和其他服务连接，平台本身不绑定特定 LLM 提供商。

## 3. 系统架构

```
┌──────────────────────────────────────────────────────┐
│                   React Frontend                      │
│  ┌──────┐ ┌──────┐ ┌───────┐ ┌──────┐ ┌──────────┐  │
│  │ 对话  │ │ 任务  │ │ Agent │ │ 插件  │ │ 市场/设置 │  │
│  │ 界面  │ │ 管理  │ │ 管理  │ │ 管理  │ │         │  │
│  └──────┘ └──────┘ └───────┘ └──────┘ └──────────┘  │
└───────────────────────┬──────────────────────────────┘
                        │ ConnectRPC (Unary + Server Stream)
┌───────────────────────▼──────────────────────────────┐
│                   Go API Server                       │
│  ┌──────────┐ ┌───────────┐ ┌──────────────────────┐ │
│  │ 用户认证  │ │ 资源管理   │ │ 任务调度器            │ │
│  │ (Auth)   │ │ (CRUD)    │ │ (Task Scheduler)     │ │
│  └──────────┘ └───────────┘ └──────────┬───────────┘ │
│  ┌──────────┐ ┌───────────┐            │             │
│  │ 流式转发  │ │ 插件仓库   │            │             │
│  │ (Stream  │ │ (Plugin   │            │             │
│  │  Proxy)  │ │  Store)   │            │             │
│  └──────────┘ └───────────┘            │             │
└────────────────────────────────────────┼─────────────┘
                                         │ K8s API
┌────────────────────────────────────────▼─────────────┐
│                  Kubernetes Cluster                    │
│                                                       │
│  ┌────────────── Pod (任务沙箱) ───────────────────┐   │
│  │  ┌──────────────┐   ┌────────────────────────┐  │  │
│  │  │ Runner       │   │ PersistentVolume       │  │  │
│  │  │ (Go, PID 1)  │   │ /workspace (工作目录)   │  │  │
│  │  │  └─ fork CC  │──►│ /plugins   (插件目录)   │  │  │
│  │  └──────────────┘   └────────────────────────┘  │  │
│  │  环境变量注入（API Keys, 配置等）                   │  │
│  └─────────────────────────────────────────────────┘  │
└───────────────────────────────────────────────────────┘

┌───────────────────────────────────────────────────────┐
│                     Data Layer                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐            │
│  │  MySQL   │  │  Redis   │  │  S3/OSS  │            │
│  │ 业务数据  │  │ 会话缓存  │  │ 文件归档  │            │
│  └──────────┘  └──────────┘  └──────────┘            │
└───────────────────────────────────────────────────────┘
```

### 3.1 通信协议

全栈采用 ConnectRPC，一套 .proto 文件生成前后端代码：

- **前端 ↔ API Server**：Connect 协议（HTTP/1.1），Unary RPC 处理 CRUD 操作，Server Stream 处理对话消息实时推送
- **API Server ↔ Pod Runner**：gRPC Bidirectional Stream，双向实时转发对话数据

### 3.2 沙箱 Pod 架构

单容器模式，Go 编写的 Runner 作为 PID 1：

1. Runner 启动，暴露 gRPC 接口等待 API Server 连接
2. 收到会话启动指令后，fork Claude Code 子进程（`--json` 模式）
3. 通过 stdin pipe 将用户消息写入 CC
4. 通过 stdout pipe 读取 CC 的 JSON 事件流，转发给 API Server
5. 处理心跳上报、资源监控

### 3.3 Claude Code 交互

CC 以常驻进程 + `--json` 模式运行，输出结构化 JSON 事件流。天然支持 human-in-the-loop：

| 场景 | CC 行为 | 平台处理 |
|------|---------|---------|
| 工具执行审批 | 输出 permission_request，等 stdin | 前端展示审批按钮 |
| Agent 向用户提问 | 输出 text + 等待 stdin | 前端展示为对话消息 |
| 用户主动发消息 | stdin 接收新输入 | 前端正常发送 |
| 用户中断执行 | SIGINT 信号 | 前端"停止"按钮触发 |

## 4. 数据模型

```
User (用户)
├── id, username, email, password_hash
├── created_at, updated_at

EnvVariable (环境变量)
├── id, user_id, key, encrypted_value
├── scope (global / per-task)
├── created_at, updated_at

Plugin (插件)
├── id, user_id, name, description
├── type (skill / hook / command / rule)
├── visibility (private / public)
├── published_at
├── created_at, updated_at

PluginVersion (插件版本)
├── id, plugin_id, version
├── content (插件内容)
├── created_at

Agent (Agent)
├── id, user_id, name, description, icon
├── visibility (private / public)
├── published_at
├── created_at, updated_at

AgentVersion (Agent 版本)
├── id, agent_id, version
├── system_prompt
├── created_at

AgentVersionPlugin (Agent 版本绑定的插件)
├── agent_version_id, plugin_version_id

Task (任务)
├── id, user_id, agent_version_id, name
├── status (pending / running / paused / completed / expired)
├── pod_name (K8s Pod 名称)
├── volume_name (PersistentVolume 名称)
├── expires_at (最长保留期限)
├── created_at, updated_at

TaskPlugin (任务额外加载的插件)
├── task_id, plugin_version_id

Message (对话消息)
├── id, task_id, role (user / assistant / system)
├── content
├── metadata (工具调用记录、token 用量等)
├── created_at
```

## 5. 任务生命周期

```
创建任务 [pending]
  │  创建 PVC、合并插件、准备环境变量
  ▼
运行中 [running]
  │  K8s 创建 Pod，Runner 启动 CC 进程
  │  用户与 Agent 实时对话
  │
  ├── 用户暂停 / 空闲超时 → [paused]
  │     Pod 删除，PV 保留
  │     恢复时：新建 Pod，挂载同一 PV
  │     从 MySQL 加载对话历史喂给新 CC 进程
  │
  ├── 用户结束 → [completed]
  │     用户可下载产出物，PV 保留至过期
  │
  └── 超过保留期限 → [expired]
        PV 删除，文件归档到 S3/OSS（可选）
```

## 6. 插件注入流程

任务启动时：

1. 查询 AgentVersion 绑定的 PluginVersion 列表
2. 查询 Task 额外绑定的 PluginVersion 列表
3. 合并去重
4. 按类型写入 PV 对应目录：
   ```
   /plugins/
   ├── skills/
   │   └── *.md
   ├── commands/
   │   └── *.md
   └── rules/
       └── *.md
   ```
5. Hooks 写入 CC 的 settings.json
6. 启动 CC，指定 `--plugins-dir /plugins`

## 7. 市场机制

Agent 市场和插件市场，机制统一：

- **发布**：用户将 Agent/Plugin 的某个 Version 设为 public
- **安装**：其他用户安装的是原版的引用（不复制），可在创建 Agent 或 Task 时选用
- **版本升级**：安装锁定具体版本，新版本发布后提示可升级，不自动生效
- **首期功能**：列表页（筛选、搜索、按安装数排序）+ 详情页（描述、版本历史、安装按钮）

## 8. 前端页面结构

Manus 风格双栏布局：

### 页面列表

| 页面 | 说明 |
|------|------|
| 任务列表页 | 查看所有任务及状态 |
| 任务对话页 | 核心交互页面，左对话 + 右工作区 |
| Agent 管理页 | 创建/编辑 Agent，管理版本，绑定插件 |
| 插件管理页 | 创建/编辑各类型插件，管理版本 |
| 市场页 | 浏览和安装公开的 Agent 和插件 |
| 设置页 | 环境变量管理、账户设置 |

### 任务对话页布局

- **左侧（~40%）**：对话流 — 用户消息、Agent 回复、工具调用折叠展示、权限审批卡片、输入框
- **右侧（~60%）**：工作区 — Tab 切换（文件 / 终端 / 预览），文件 Tab 包含文件树 + 代码预览

### 创建任务流程

选择 Agent（及版本）→ 可选：额外加载插件 → 创建 → 进入对话页

## 9. API 设计

全部通过 ConnectRPC 定义，核心 Service：

```protobuf
service AuthService {
  rpc Register(RegisterRequest) returns (RegisterResponse);
  rpc Login(LoginRequest) returns (LoginResponse);
}

service PluginService {
  rpc ListPlugins(ListPluginsRequest) returns (ListPluginsResponse);
  rpc CreatePlugin(CreatePluginRequest) returns (Plugin);
  rpc GetPlugin(GetPluginRequest) returns (Plugin);
  rpc UpdatePlugin(UpdatePluginRequest) returns (Plugin);
  rpc DeletePlugin(DeletePluginRequest) returns (Empty);
  rpc CreatePluginVersion(CreatePluginVersionRequest) returns (PluginVersion);
  rpc ListPluginVersions(ListPluginVersionsRequest) returns (ListPluginVersionsResponse);
  rpc SetPluginVisibility(SetVisibilityRequest) returns (Plugin);
}

service AgentService {
  rpc ListAgents(ListAgentsRequest) returns (ListAgentsResponse);
  rpc CreateAgent(CreateAgentRequest) returns (Agent);
  rpc GetAgent(GetAgentRequest) returns (Agent);
  rpc UpdateAgent(UpdateAgentRequest) returns (Agent);
  rpc DeleteAgent(DeleteAgentRequest) returns (Empty);
  rpc CreateAgentVersion(CreateAgentVersionRequest) returns (AgentVersion);
  rpc ListAgentVersions(ListAgentVersionsRequest) returns (ListAgentVersionsResponse);
  rpc SetAgentVisibility(SetVisibilityRequest) returns (Agent);
}

service TaskService {
  rpc ListTasks(ListTasksRequest) returns (ListTasksResponse);
  rpc CreateTask(CreateTaskRequest) returns (Task);
  rpc GetTask(GetTaskRequest) returns (Task);
  rpc DeleteTask(DeleteTaskRequest) returns (Empty);
  rpc PauseTask(PauseTaskRequest) returns (Task);
  rpc ResumeTask(ResumeTaskRequest) returns (Task);
  rpc StopTask(StopTaskRequest) returns (Task);
  rpc ListTaskFiles(ListTaskFilesRequest) returns (ListTaskFilesResponse);
  rpc GetTaskFile(GetTaskFileRequest) returns (TaskFileContent);
  rpc ListMessages(ListMessagesRequest) returns (ListMessagesResponse);
  rpc SendMessage(SendMessageRequest) returns (Empty);          // 用户发消息 (Unary)
  rpc PermissionRespond(PermissionRespondRequest) returns (Empty); // 权限审批 (Unary)
  rpc Interrupt(InterruptRequest) returns (Empty);               // 中断执行 (Unary)
  rpc Subscribe(SubscribeRequest) returns (stream TaskEvent);    // 订阅任务事件流 (Server Stream)
}

service MarketplaceService {
  rpc ListMarketplacePlugins(ListMarketplaceRequest) returns (ListPluginsResponse);
  rpc ListMarketplaceAgents(ListMarketplaceRequest) returns (ListAgentsResponse);
  rpc InstallPlugin(InstallRequest) returns (Empty);
  rpc InstallAgent(InstallRequest) returns (Empty);
}

service EnvVarService {
  rpc ListEnvVars(ListEnvVarsRequest) returns (ListEnvVarsResponse);
  rpc CreateEnvVar(CreateEnvVarRequest) returns (EnvVar);
  rpc UpdateEnvVar(UpdateEnvVarRequest) returns (EnvVar);
  rpc DeleteEnvVar(DeleteEnvVarRequest) returns (Empty);
}
```

### 前端 ↔ API Server

- Unary RPC：所有 CRUD 操作 + 用户发消息 / 权限审批 / 中断
- Server Stream：`Subscribe` RPC 推送 Agent 的实时事件（文本输出、工具调用、权限请求、文件变更等）

### API Server ↔ Pod Runner

```protobuf
service RunnerService {
  rpc Session(stream SessionRequest) returns (stream SessionResponse);  // 双向流
}
```

Runner 内部服务，API Server 通过 K8s Service 或 Pod IP 连接。

## 10. 技术栈

| 层级 | 技术选型 |
|------|---------|
| 前端 | React + TypeScript + @connectrpc/connect-web |
| 后端 | Go + connectrpc/connect-go |
| 协议 | ConnectRPC / gRPC (protobuf) |
| 数据库 | MySQL |
| 缓存 | Redis |
| 对象存储 | S3 / OSS（文件归档） |
| 容器 | Docker |
| 编排 | Kubernetes |
| AI 引擎 | Claude Code（沙箱内运行） |

## 11. 权限模型

首期：简单用户体系，每个用户拥有独立的 Agent、插件、任务，仅通过市场共享。

后续扩展：组织 → 团队 → 成员层级，团队内共享。
