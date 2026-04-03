// ===== 响应信封 =====
export interface ApiEnvelope<T> {
  data?: T;
  error?: ApiError;
  pagination?: Pagination;
  meta?: { requestId: string };
}

export interface ApiError {
  code: string;
  message: string;
  details?: FieldError[];
}

export interface FieldError {
  field: string;
  issue: string;
}

export interface Pagination {
  cursor?: string;
  hasMore: boolean;
  total?: number;
}

// ===== 认证 =====
export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
}

export interface UserToken {
  userId: string;
  username: string;
  email: string;
  token: string;
}

// ===== 插件 =====
export interface Plugin {
  id: string;
  userId: string;
  name: string;
  description: string;
  type: PluginType;
  visibility: Visibility;
  publishedAt: number;
  createdAt: number;
  updatedAt: number;
}

export const PluginType = { Skill: 0, Hook: 1, Command: 2, Rule: 3 } as const;
export type PluginType = (typeof PluginType)[keyof typeof PluginType];

export const Visibility = { Private: 0, Public: 1 } as const;
export type Visibility = (typeof Visibility)[keyof typeof Visibility];

export interface CreatePluginRequest {
  name: string;
  description: string;
  type: PluginType;
}

export interface UpdatePluginRequest {
  name: string;
  description: string;
}

export interface PluginVersion {
  id: string;
  pluginId: string;
  versionNumber: number;
  content: string;
  createdAt: number;
}

export interface CreatePluginVersionRequest {
  content: string;
}

export interface UpdateVisibilityRequest {
  visibility: Visibility;
}

// ===== Agent =====
export interface Agent {
  id: string;
  userId: string;
  name: string;
  description: string;
  icon: string;
  visibility: Visibility;
  publishedAt: number;
  createdAt: number;
  updatedAt: number;
}

export interface CreateAgentRequest {
  name: string;
  description: string;
  icon: string;
}

export interface UpdateAgentRequest {
  name: string;
  description: string;
  icon: string;
}

export interface AgentVersion {
  id: string;
  agentId: string;
  versionNumber: number;
  systemPrompt: string;
  pluginVersionIds: string[];
  createdAt: number;
}

export interface CreateAgentVersionRequest {
  systemPrompt: string;
  pluginVersionIds: string[];
}

// ===== 任务 =====
export const TaskStatus = { Pending: 0, Running: 1, Paused: 2, Completed: 3, Expired: 4 } as const;
export type TaskStatus = (typeof TaskStatus)[keyof typeof TaskStatus];

export interface Task {
  id: string;
  userId: string;
  agentVersionId: string;
  name: string;
  status: TaskStatus;
  podName: string;
  volumeName: string;
  pluginVersionIds: string[];
  expiresAt: number;
  createdAt: number;
  updatedAt: number;
}

export interface CreateTaskRequest {
  agentVersionId: string;
  name: string;
  pluginVersionIds: string[];
}

export const MessageRole = { User: 0, Assistant: 1, System: 2 } as const;
export type MessageRole = (typeof MessageRole)[keyof typeof MessageRole];

export interface Message {
  id: string;
  taskId: string;
  role: MessageRole;
  content: string;
  metadata: string;
  createdAt: number;
}

// ===== 环境变量 =====
export interface EnvVar {
  id: string;
  key: string;
  maskedValue: string;
  scope: number;
  createdAt: number;
  updatedAt: number;
}

export interface CreateEnvVarRequest {
  key: string;
  value: string;
  scope: number;
}

export interface UpdateEnvVarRequest {
  value: string;
  scope: number;
}

// ===== 市场 =====
export interface MarketplacePlugin {
  id: string;
  authorId: string;
  name: string;
  description: string;
  type: PluginType;
  installCount: number;
  installed: boolean;
  publishedAt: number;
  createdAt: number;
}

export interface MarketplacePluginDetail extends MarketplacePlugin {
  installedVersionId: string;
  versions: VersionSummary[];
}

export interface MarketplaceAgent {
  id: string;
  authorId: string;
  name: string;
  description: string;
  icon: string;
  installCount: number;
  installed: boolean;
  publishedAt: number;
  createdAt: number;
}

export interface MarketplaceAgentDetail extends MarketplaceAgent {
  installedVersionId: string;
  versions: VersionSummary[];
}

export interface VersionSummary {
  id: string;
  versionNumber: number;
  createdAt: number;
}

export interface InstallRequest {
  versionId: string;
}

// ===== 查询参数 =====
export interface CursorParams {
  limit?: number;
  cursor?: string;
}

export interface OffsetParams {
  limit?: number;
  offset?: number;
  search?: string;
}

export interface MarketplacePluginParams extends OffsetParams {
  type?: PluginType;
}
