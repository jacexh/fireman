---
last_updated: 2026-04-03
updated_by: superpowers-memory:rebuild
triggered_by_plan: "none"
---

# Features

## 已实现

### Plan 1: Backend Foundation
- 用户注册/登录（JWT 24h 过期，bcrypt 密码）
- 环境变量 CRUD（AES-256-GCM 加密存储，Global/PerTask 作用域）
- DDD 项目骨架 + fx 依赖注入

### Plan 2: Plugin Management
- Plugin CRUD（4 种类型: Skill/Hook/Command/Rule）
- 版本管理（顺序版本号，内容不可变）
- 可见性切换（Private/Public），首次发布触发领域事件

### Plan 3: Agent Management
- Agent CRUD（名称/描述/图标）
- 版本快照（SystemPrompt + PluginVersionIDs 绑定）
- 可见性和发布生命周期

### Plan 4: Task Management
- Task 状态机（Pending → Running → Paused/Completed/Expired）
- Message 存储（User/Assistant/System 角色，append-only）
- 生命周期控制端点（start/pause/resume/stop）
- 可配置过期时间（默认 168h）

### Plan 5: Pod Runner
- Runner 二进制（K8s Pod 内 PID 1）
- Claude Code 子进程管理（stdin/stdout 流式通信）
- gRPC 双向流（RunnerService.Session）
- K8s Pod/PVC 编排（配给/回收/重配给/清理）
- WebSocket ↔ gRPC 桥接（connWriter 互斥锁）
- 跨上下文 BootstrapFetcher（系统提示词 + 插件 + 环境变量）
- 会话期间 assistant 消息自动持久化

### Plan 6: Marketplace
- 独立限界上下文（Installation 聚合根）
- 公共 Plugin/Agent 浏览和搜索（带分页/过滤）
- 安装/卸载端点
- 安装幂等（重复安装 = 版本升级）
- 跨上下文 ResourceValidator

### Plan 7: Frontend Foundation
- React 19 + TypeScript SPA（Vite 构建）
- 认证页面（登录/注册）+ AuthGuard 路由保护
- Sidebar 导航布局
- Plugin 管理页面（列表/创建/编辑/详情/版本）
- Agent 管理页面（列表/创建/编辑/详情/版本）
- Marketplace 页面（Plugin/Agent 浏览/详情/安装/卸载）
- Settings 页面（环境变量管理）
- Task 列表页 + 创建对话框
- 类型安全 API 客户端（Bearer token 注入）

### Plan 8: Task Conversation Page
- 双窗格布局（左: 聊天 40%，右: 工作区活动 60%）
- WebSocket 实时流式通信
- 聊天消息组件（ChatMessage, ToolCallBlock, PermissionCard）
- ChatItem 判别联合类型（exhaustive switch）
- REST API 加载消息历史（useTaskMessages hook）
- useTaskWebSocket hook（连接/断开/发送/权限响应/中断）
- 工作区面板（文件变更 + 工具调用跟踪）
- 流式文本缓冲（assistant 回复实时显示）

## 未实现

- Redis 缓存层
- S3/OSS 文件归档
- 任务过期自动清理（定时任务）
- 前端主题切换（next-themes 已引入但未完全集成）
