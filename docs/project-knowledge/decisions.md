---
last_updated: 2026-04-03
updated_by: superpowers-memory:rebuild
triggered_by_plan: "none"
---

# Architectural Decision Records

## ADR-001: DDD + Clean Architecture + Vertical Slicing
每个限界上下文 `internal/{context}/` 包含完整四层。选择垂直切片而非水平分层，降低跨模块耦合。

## ADR-002: Repository Save() 语义
`Save()` 根据 version 字段判断 insert/update。version==0 为新建，>0 为更新。简化应用层代码，避免 Create/Update 分离。

## ADR-003: CQRS — QueryRepository 在 Application 层
命令仓储（Repository）定义在 domain 层，查询仓储（QueryRepository）定义在 application 层。读模型可跨聚合拼装，不受领域边界约束。

## ADR-004: 前端 REST/WS，内部 gRPC
浏览器通信使用 REST + WebSocket（兼容性好），API Server 与 Runner Pod 之间使用 gRPC 双向流（高性能 + 强类型）。

## ADR-005: 软删除 — deleted_at bigint
所有表（message 除外）使用 `deleted_at bigint` 字段。0=活跃，>0=删除时间戳。唯一索引包含 deleted_at 允许重建同名记录。

## ADR-006: AES-256-GCM 加密
环境变量值使用 AES-256-GCM 加密存储，随机 nonce 前缀。32 字节密钥来自配置文件。

## ADR-007: JWT HS256 + 显式算法校验
使用 HMAC-SHA256 签名 JWT。验证时显式指定 `WithValidMethods(["HS256"])` 防止算法替换攻击。

## ADR-008: 领域层使用 time.Time
领域对象使用 Go 标准 `time.Time`，持久化层负责与 bigint 毫秒互转。避免领域层依赖基础设施类型。

## ADR-009: Plugin 双聚合设计
Plugin（聚合根）和 PluginVersion（实体）分属同一限界上下文但独立仓储。版本内容不可变，支持顺序版本号。Agent 采用相同模式。

## ADR-010: xorm version tag 乐观锁
利用 xorm 内置 `version` tag 自动递增和冲突检测，无需手动 CAS 实现。

## ADR-011: BootstrapFetcher 跨上下文例外
Task 启动时需读取 Plugin/Agent/EnvVar 数据组装 BootstrapData。通过基础设施层的 BootstrapFetcher 实现跨上下文读取，领域层不感知。

## ADR-012: 插件通过 gRPC 传输
Runner Pod 启动时通过 gRPC StartSession 接收插件内容，而非预写入 PVC。简化 PVC 管理，插件内容实时获取。

## ADR-013: 同步 Pod 配给
Task.Start() 同步等待 Pod Ready，简化状态管理。未来可改为异步 + 回调。

## ADR-014: Marketplace 独立限界上下文
Installation 聚合根独立于 Plugin/Agent 上下文。通过基础设施层 ResourceValidator 跨上下文校验资源存在性，QueryRepository 直接查询公共资源表。

## ADR-015: 安装幂等
重复安装同一 Plugin/Agent 等同于版本升级（更新 VersionID），无需先卸载再安装。

## ADR-016: WebSocket JWT via Query Parameter
浏览器 WebSocket API 无法发送自定义 HTTP Header。JWT token 通过 `?token=` 查询参数传递。已知风险：token 可能出现在服务器日志中（已在代码中注释标注）。

## ADR-017: connWriter 互斥锁
gorilla/websocket 要求单一并发写入者。使用 `connWriter` struct 封装 `sync.Mutex`，所有 WebSocket 写入通过 `cw.writeMessage()` 序列化。
