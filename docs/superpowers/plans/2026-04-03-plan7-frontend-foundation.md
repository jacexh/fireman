# Plan 7: 前端基础 + 管理页面 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 搭建 React + TypeScript 前端项目，实现认证、插件管理、Agent 管理、环境变量设置、市场浏览、任务列表等所有非实时对话页面。

**Architecture:** Vite + React 19 + TypeScript 单页应用，使用 React Router v7 路由、TanStack Query 管理服务端状态、Zustand 管理客户端状态（auth token）、Tailwind CSS v4 + shadcn/ui 组件库。API 客户端层封装 fetch，自动注入 JWT、统一错误处理。

**Tech Stack:** React 19, TypeScript 5, Vite 6, React Router 7, TanStack Query 5, Zustand 5, Tailwind CSS 4, shadcn/ui, Lucide React icons

---

## 文件结构

```
web/
├── index.html
├── package.json
├── tsconfig.json
├── tsconfig.app.json
├── tsconfig.node.json
├── vite.config.ts
├── tailwind.config.ts           # Tailwind 配置（shadcn 需要）
├── components.json              # shadcn/ui 配置
├── src/
│   ├── main.tsx                 # React 入口
│   ├── App.tsx                  # Router 配置
│   ├── index.css                # Tailwind 指令 + CSS 变量
│   ├── vite-env.d.ts
│   ├── lib/
│   │   ├── api-client.ts        # fetch 封装，JWT 注入，错误处理
│   │   ├── utils.ts             # shadcn cn() 工具
│   │   └── constants.ts         # 枚举映射、API base URL
│   ├── types/
│   │   └── api.ts               # 所有 API 请求/响应 TypeScript 类型
│   ├── stores/
│   │   └── auth-store.ts        # Zustand auth store (token + user)
│   ├── hooks/
│   │   ├── use-auth.ts          # 登录/注册/登出 mutations
│   │   ├── use-plugins.ts       # 插件 CRUD queries/mutations
│   │   ├── use-agents.ts        # Agent CRUD queries/mutations
│   │   ├── use-env-vars.ts      # 环境变量 queries/mutations
│   │   ├── use-tasks.ts         # 任务 queries/mutations
│   │   └── use-marketplace.ts   # 市场 queries/mutations
│   ├── components/
│   │   ├── ui/                  # shadcn/ui 生成的基础组件
│   │   ├── app-layout.tsx       # 侧边栏 + 顶栏 + 内容区布局
│   │   ├── auth-guard.tsx       # 认证路由守卫
│   │   ├── pagination.tsx       # 通用分页组件（cursor + offset 两种模式）
│   │   └── confirm-dialog.tsx   # 通用确认弹窗
│   ├── pages/
│   │   ├── login.tsx
│   │   ├── register.tsx
│   │   ├── plugins/
│   │   │   ├── plugin-list.tsx
│   │   │   ├── plugin-detail.tsx
│   │   │   └── plugin-form.tsx      # 创建/编辑共用表单
│   │   ├── agents/
│   │   │   ├── agent-list.tsx
│   │   │   ├── agent-detail.tsx
│   │   │   └── agent-form.tsx
│   │   ├── tasks/
│   │   │   ├── task-list.tsx
│   │   │   └── task-create-dialog.tsx
│   │   ├── marketplace/
│   │   │   ├── marketplace-plugins.tsx
│   │   │   ├── marketplace-agents.tsx
│   │   │   ├── marketplace-plugin-detail.tsx
│   │   │   └── marketplace-agent-detail.tsx
│   │   └── settings/
│   │       └── env-vars.tsx
```

---

## Task 1: 项目脚手架

**Files:**
- Create: `web/package.json`
- Create: `web/index.html`
- Create: `web/vite.config.ts`
- Create: `web/tsconfig.json`
- Create: `web/tsconfig.app.json`
- Create: `web/tsconfig.node.json`
- Create: `web/src/main.tsx`
- Create: `web/src/App.tsx`
- Create: `web/src/index.css`
- Create: `web/src/vite-env.d.ts`

- [ ] **Step 1: 初始化 Vite React-TS 项目**

```bash
cd /home/xuhao/fireman
npm create vite@latest web -- --template react-ts
```

- [ ] **Step 2: 安装核心依赖**

```bash
cd /home/xuhao/fireman/web
npm install react-router@7 @tanstack/react-query@5 zustand@5 lucide-react
npm install -D tailwindcss@4 @tailwindcss/vite@4
```

- [ ] **Step 3: 配置 Tailwind CSS v4**

替换 `web/src/index.css` 内容为：

```css
@import "tailwindcss";

:root {
  --background: 0 0% 100%;
  --foreground: 240 10% 3.9%;
  --card: 0 0% 100%;
  --card-foreground: 240 10% 3.9%;
  --popover: 0 0% 100%;
  --popover-foreground: 240 10% 3.9%;
  --primary: 240 5.9% 10%;
  --primary-foreground: 0 0% 98%;
  --secondary: 240 4.8% 95.9%;
  --secondary-foreground: 240 5.9% 10%;
  --muted: 240 4.8% 95.9%;
  --muted-foreground: 240 3.8% 46.1%;
  --accent: 240 4.8% 95.9%;
  --accent-foreground: 240 5.9% 10%;
  --destructive: 0 84.2% 60.2%;
  --destructive-foreground: 0 0% 98%;
  --border: 240 5.9% 90%;
  --input: 240 5.9% 90%;
  --ring: 240 5.9% 10%;
  --radius: 0.5rem;
}

.dark {
  --background: 240 10% 3.9%;
  --foreground: 0 0% 98%;
  --card: 240 10% 3.9%;
  --card-foreground: 0 0% 98%;
  --popover: 240 10% 3.9%;
  --popover-foreground: 0 0% 98%;
  --primary: 0 0% 98%;
  --primary-foreground: 240 5.9% 10%;
  --secondary: 240 3.7% 15.9%;
  --secondary-foreground: 0 0% 98%;
  --muted: 240 3.7% 15.9%;
  --muted-foreground: 240 5% 64.9%;
  --accent: 240 3.7% 15.9%;
  --accent-foreground: 0 0% 98%;
  --destructive: 0 62.8% 30.6%;
  --destructive-foreground: 0 0% 98%;
  --border: 240 3.7% 15.9%;
  --input: 240 3.7% 15.9%;
  --ring: 240 4.9% 83.9%;
}

* {
  @apply border-border;
}

body {
  @apply bg-background text-foreground;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
}
```

- [ ] **Step 4: 配置 Vite（Tailwind 插件 + API 代理）**

替换 `web/vite.config.ts`：

```ts
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import path from "path";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
  server: {
    port: 3000,
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
});
```

- [ ] **Step 5: 配置 tsconfig path alias**

替换 `web/tsconfig.app.json` 中 `compilerOptions` 添加：

```json
{
  "compilerOptions": {
    "baseUrl": ".",
    "paths": {
      "@/*": ["./src/*"]
    }
  }
}
```

- [ ] **Step 6: 创建初始 App.tsx（空路由占位）**

替换 `web/src/App.tsx`：

```tsx
import { BrowserRouter, Routes, Route } from "react-router";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<div>Fireman</div>} />
      </Routes>
    </BrowserRouter>
  );
}
```

替换 `web/src/main.tsx`：

```tsx
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import App from "./App";
import "./index.css";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <App />
    </QueryClientProvider>
  </StrictMode>
);
```

- [ ] **Step 7: 安装 shadcn/ui 并添加基础组件**

```bash
cd /home/xuhao/fireman/web
npx shadcn@latest init -d
npx shadcn@latest add button input label card dialog select textarea badge table tabs toast sonner
```

- [ ] **Step 8: 验证项目启动**

```bash
cd /home/xuhao/fireman/web && npm run dev
```

预期：浏览器打开 http://localhost:3000 显示 "Fireman"。

- [ ] **Step 9: 提交**

```bash
cd /home/xuhao/fireman
git add web/
git commit -m "feat(web): scaffold React + TypeScript project with Vite, Tailwind, shadcn/ui"
```

---

## Task 2: TypeScript 类型定义 + API 客户端

**Files:**
- Create: `web/src/types/api.ts`
- Create: `web/src/lib/api-client.ts`
- Create: `web/src/lib/constants.ts`
- Create: `web/src/lib/utils.ts`

- [ ] **Step 1: 创建 API 类型定义**

创建 `web/src/types/api.ts`：

```ts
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

export enum PluginType {
  Skill = 0,
  Hook = 1,
  Command = 2,
  Rule = 3,
}

export enum Visibility {
  Private = 0,
  Public = 1,
}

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
export enum TaskStatus {
  Pending = 0,
  Running = 1,
  Paused = 2,
  Completed = 3,
  Expired = 4,
}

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

export interface Message {
  id: string;
  taskId: string;
  role: number; // 0=user, 1=assistant, 2=system
  content: string;
  metadata: string;
  createdAt: number;
}

// ===== 环境变量 =====
export interface EnvVar {
  id: string;
  key: string;
  maskedValue: string;
  scope: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreateEnvVarRequest {
  key: string;
  value: string;
  scope: number; // 0=global, 1=per-task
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
```

- [ ] **Step 2: 创建常量映射**

创建 `web/src/lib/constants.ts`：

```ts
import { PluginType, Visibility, TaskStatus } from "@/types/api";

export const PLUGIN_TYPE_LABELS: Record<PluginType, string> = {
  [PluginType.Skill]: "Skill",
  [PluginType.Hook]: "Hook",
  [PluginType.Command]: "Command",
  [PluginType.Rule]: "Rule",
};

export const VISIBILITY_LABELS: Record<Visibility, string> = {
  [Visibility.Private]: "Private",
  [Visibility.Public]: "Public",
};

export const TASK_STATUS_LABELS: Record<TaskStatus, string> = {
  [TaskStatus.Pending]: "Pending",
  [TaskStatus.Running]: "Running",
  [TaskStatus.Paused]: "Paused",
  [TaskStatus.Completed]: "Completed",
  [TaskStatus.Expired]: "Expired",
};

export const TASK_STATUS_COLORS: Record<TaskStatus, string> = {
  [TaskStatus.Pending]: "bg-gray-100 text-gray-700",
  [TaskStatus.Running]: "bg-green-100 text-green-700",
  [TaskStatus.Paused]: "bg-yellow-100 text-yellow-700",
  [TaskStatus.Completed]: "bg-blue-100 text-blue-700",
  [TaskStatus.Expired]: "bg-red-100 text-red-700",
};
```

- [ ] **Step 3: 创建 shadcn cn() 工具**

创建 `web/src/lib/utils.ts`：

```ts
import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatTimestamp(ms: number): string {
  if (!ms) return "-";
  return new Date(ms).toLocaleString();
}
```

注意：shadcn init 可能已经创建了此文件，如已存在则添加 `formatTimestamp`。

- [ ] **Step 4: 创建 API 客户端**

创建 `web/src/lib/api-client.ts`：

```ts
import type { ApiEnvelope, ApiError } from "@/types/api";

export class ApiClientError extends Error {
  constructor(
    public status: number,
    public apiError: ApiError
  ) {
    super(apiError.message);
    this.name = "ApiClientError";
  }
}

function getToken(): string | null {
  const stored = localStorage.getItem("auth");
  if (!stored) return null;
  try {
    const parsed = JSON.parse(stored);
    return parsed.state?.token ?? null;
  } catch {
    return null;
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<ApiEnvelope<T>> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };

  const token = getToken();
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(path, { ...options, headers });

  // 204 No Content
  if (res.status === 204) {
    return {} as ApiEnvelope<T>;
  }

  const envelope: ApiEnvelope<T> = await res.json();

  if (!res.ok) {
    throw new ApiClientError(
      res.status,
      envelope.error ?? { code: "UNKNOWN", message: res.statusText }
    );
  }

  return envelope;
}

function buildQuery(params: Record<string, unknown>): string {
  const qs = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== "") {
      qs.set(key, String(value));
    }
  }
  const str = qs.toString();
  return str ? `?${str}` : "";
}

export const api = {
  get: <T>(path: string, params?: Record<string, unknown>) =>
    request<T>(`${path}${params ? buildQuery(params) : ""}`),

  post: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: "POST",
      body: body ? JSON.stringify(body) : undefined,
    }),

  put: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: "PUT",
      body: body ? JSON.stringify(body) : undefined,
    }),

  delete: <T>(path: string) => request<T>(path, { method: "DELETE" }),
};
```

- [ ] **Step 5: 安装 clsx 和 tailwind-merge 依赖**

```bash
cd /home/xuhao/fireman/web
npm install clsx tailwind-merge
```

注意：shadcn init 可能已安装这些，如已存在则跳过。

- [ ] **Step 6: 验证类型编译通过**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
```

预期：无错误输出。

- [ ] **Step 7: 提交**

```bash
cd /home/xuhao/fireman
git add web/src/types/ web/src/lib/
git commit -m "feat(web): add TypeScript API types, API client, and utility functions"
```

---

## Task 3: 认证 Store + 路由 + 登录/注册页面

**Files:**
- Create: `web/src/stores/auth-store.ts`
- Create: `web/src/hooks/use-auth.ts`
- Create: `web/src/components/auth-guard.tsx`
- Create: `web/src/pages/login.tsx`
- Create: `web/src/pages/register.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建 Zustand auth store**

创建 `web/src/stores/auth-store.ts`：

```ts
import { create } from "zustand";
import { persist } from "zustand/middleware";

interface AuthState {
  token: string | null;
  userId: string | null;
  username: string | null;
  email: string | null;
  setAuth: (token: string, userId: string, username: string, email: string) => void;
  logout: () => void;
  isAuthenticated: () => boolean;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: null,
      userId: null,
      username: null,
      email: null,
      setAuth: (token, userId, username, email) =>
        set({ token, userId, username, email }),
      logout: () => set({ token: null, userId: null, username: null, email: null }),
      isAuthenticated: () => get().token !== null,
    }),
    { name: "auth" }
  )
);
```

- [ ] **Step 2: 创建 auth hooks**

创建 `web/src/hooks/use-auth.ts`：

```ts
import { useMutation } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { api } from "@/lib/api-client";
import { useAuthStore } from "@/stores/auth-store";
import type { LoginRequest, RegisterRequest, UserToken } from "@/types/api";

export function useLogin() {
  const setAuth = useAuthStore((s) => s.setAuth);
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async (data: LoginRequest) => {
      const res = await api.post<UserToken>("/api/v1/auth/login", data);
      return res.data!;
    },
    onSuccess: (data) => {
      setAuth(data.token, data.userId, data.username, data.email);
      navigate("/");
    },
  });
}

export function useRegister() {
  const setAuth = useAuthStore((s) => s.setAuth);
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async (data: RegisterRequest) => {
      const res = await api.post<UserToken>("/api/v1/auth/register", data);
      return res.data!;
    },
    onSuccess: (data) => {
      setAuth(data.token, data.userId, data.username, data.email);
      navigate("/");
    },
  });
}

export function useLogout() {
  const logout = useAuthStore((s) => s.logout);
  const navigate = useNavigate();

  return () => {
    logout();
    navigate("/login");
  };
}
```

- [ ] **Step 3: 创建 AuthGuard 组件**

创建 `web/src/components/auth-guard.tsx`：

```tsx
import { Navigate, Outlet } from "react-router";
import { useAuthStore } from "@/stores/auth-store";

export function AuthGuard() {
  const token = useAuthStore((s) => s.token);

  if (!token) {
    return <Navigate to="/login" replace />;
  }

  return <Outlet />;
}
```

- [ ] **Step 4: 创建登录页面**

创建 `web/src/pages/login.tsx`：

```tsx
import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useLogin } from "@/hooks/use-auth";
import { ApiClientError } from "@/lib/api-client";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const login = useLogin();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    login.mutate({ email, password });
  };

  return (
    <div className="flex min-h-screen items-center justify-center">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle className="text-2xl text-center">Fireman</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
              />
            </div>
            {login.error && (
              <p className="text-sm text-destructive">
                {login.error instanceof ApiClientError
                  ? login.error.apiError.message
                  : "Login failed"}
              </p>
            )}
            <Button type="submit" className="w-full" disabled={login.isPending}>
              {login.isPending ? "Logging in..." : "Login"}
            </Button>
            <p className="text-center text-sm text-muted-foreground">
              Don't have an account?{" "}
              <Link to="/register" className="text-primary underline">
                Register
              </Link>
            </p>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 5: 创建注册页面**

创建 `web/src/pages/register.tsx`：

```tsx
import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useRegister } from "@/hooks/use-auth";
import { ApiClientError } from "@/lib/api-client";

export default function RegisterPage() {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const register = useRegister();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    register.mutate({ username, email, password });
  };

  return (
    <div className="flex min-h-screen items-center justify-center">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle className="text-2xl text-center">Create Account</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="username">Username</Label>
              <Input
                id="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                minLength={8}
              />
            </div>
            {register.error && (
              <p className="text-sm text-destructive">
                {register.error instanceof ApiClientError
                  ? register.error.apiError.message
                  : "Registration failed"}
              </p>
            )}
            <Button type="submit" className="w-full" disabled={register.isPending}>
              {register.isPending ? "Creating account..." : "Register"}
            </Button>
            <p className="text-center text-sm text-muted-foreground">
              Already have an account?{" "}
              <Link to="/login" className="text-primary underline">
                Login
              </Link>
            </p>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 6: 配置路由**

替换 `web/src/App.tsx`：

```tsx
import { BrowserRouter, Routes, Route } from "react-router";
import { AuthGuard } from "@/components/auth-guard";
import LoginPage from "@/pages/login";
import RegisterPage from "@/pages/register";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route element={<AuthGuard />}>
          <Route path="/" element={<div>Dashboard (coming soon)</div>} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
```

- [ ] **Step 7: 验证登录页面可渲染**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit && npm run dev
```

预期：访问 http://localhost:3000 自动跳转到 /login，显示登录表单。

- [ ] **Step 8: 提交**

```bash
cd /home/xuhao/fireman
git add web/src/stores/ web/src/hooks/use-auth.ts web/src/components/auth-guard.tsx web/src/pages/login.tsx web/src/pages/register.tsx web/src/App.tsx
git commit -m "feat(web): add auth store, login/register pages, and route guard"
```

---

## Task 4: 应用布局 Shell

**Files:**
- Create: `web/src/components/app-layout.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建侧边栏布局组件**

创建 `web/src/components/app-layout.tsx`：

```tsx
import { NavLink, Outlet } from "react-router";
import { Button } from "@/components/ui/button";
import {
  Puzzle,
  Bot,
  ListTodo,
  Store,
  Settings,
  LogOut,
} from "lucide-react";
import { useLogout } from "@/hooks/use-auth";
import { useAuthStore } from "@/stores/auth-store";
import { cn } from "@/lib/utils";

const navItems = [
  { to: "/tasks", label: "Tasks", icon: ListTodo },
  { to: "/agents", label: "Agents", icon: Bot },
  { to: "/plugins", label: "Plugins", icon: Puzzle },
  { to: "/marketplace", label: "Marketplace", icon: Store },
  { to: "/settings", label: "Settings", icon: Settings },
];

export function AppLayout() {
  const logout = useLogout();
  const username = useAuthStore((s) => s.username);

  return (
    <div className="flex h-screen">
      {/* Sidebar */}
      <aside className="flex w-56 flex-col border-r bg-card">
        <div className="flex h-14 items-center border-b px-4">
          <span className="text-lg font-semibold">Fireman</span>
        </div>
        <nav className="flex-1 space-y-1 p-2">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) =>
                cn(
                  "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-accent text-accent-foreground"
                    : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
                )
              }
            >
              <item.icon className="h-4 w-4" />
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="border-t p-3">
          <div className="flex items-center justify-between">
            <span className="text-sm text-muted-foreground truncate">
              {username}
            </span>
            <Button variant="ghost" size="icon" onClick={logout} title="Logout">
              <LogOut className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </aside>
      {/* Main content */}
      <main className="flex-1 overflow-auto">
        <Outlet />
      </main>
    </div>
  );
}
```

- [ ] **Step 2: 更新路由使用 AppLayout**

修改 `web/src/App.tsx`：

```tsx
import { BrowserRouter, Routes, Route, Navigate } from "react-router";
import { AuthGuard } from "@/components/auth-guard";
import { AppLayout } from "@/components/app-layout";
import LoginPage from "@/pages/login";
import RegisterPage from "@/pages/register";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route element={<AuthGuard />}>
          <Route element={<AppLayout />}>
            <Route index element={<Navigate to="/tasks" replace />} />
            <Route path="/tasks" element={<div className="p-6">Tasks</div>} />
            <Route path="/agents" element={<div className="p-6">Agents</div>} />
            <Route path="/plugins" element={<div className="p-6">Plugins</div>} />
            <Route path="/marketplace" element={<div className="p-6">Marketplace</div>} />
            <Route path="/settings" element={<div className="p-6">Settings</div>} />
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
```

- [ ] **Step 3: 验证布局渲染**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
```

预期：编译通过。手动测试时，登录后应看到左侧导航栏和右侧内容区。

- [ ] **Step 4: 提交**

```bash
cd /home/xuhao/fireman
git add web/src/components/app-layout.tsx web/src/App.tsx
git commit -m "feat(web): add sidebar layout shell with navigation"
```

---

## Task 5: 插件管理页面

**Files:**
- Create: `web/src/hooks/use-plugins.ts`
- Create: `web/src/pages/plugins/plugin-list.tsx`
- Create: `web/src/pages/plugins/plugin-detail.tsx`
- Create: `web/src/pages/plugins/plugin-form.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建插件 hooks**

创建 `web/src/hooks/use-plugins.ts`：

```ts
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  Plugin,
  PluginVersion,
  CreatePluginRequest,
  UpdatePluginRequest,
  CreatePluginVersionRequest,
  UpdateVisibilityRequest,
  CursorParams,
} from "@/types/api";

export function usePlugins(params?: CursorParams) {
  return useQuery({
    queryKey: ["plugins", params],
    queryFn: async () => {
      const res = await api.get<Plugin[]>("/api/v1/plugins", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function usePlugin(id: string) {
  return useQuery({
    queryKey: ["plugins", id],
    queryFn: async () => {
      const res = await api.get<Plugin>(`/api/v1/plugins/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function usePluginVersions(pluginId: string) {
  return useQuery({
    queryKey: ["plugins", pluginId, "versions"],
    queryFn: async () => {
      const res = await api.get<PluginVersion[]>(
        `/api/v1/plugins/${pluginId}/versions`
      );
      return res.data ?? [];
    },
    enabled: !!pluginId,
  });
}

export function useCreatePlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreatePluginRequest) => {
      const res = await api.post<Plugin>("/api/v1/plugins", data);
      return res.data!;
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}

export function useUpdatePlugin(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdatePluginRequest) =>
      api.put(`/api/v1/plugins/${id}`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}

export function useDeletePlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/plugins/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}

export function useCreatePluginVersion(pluginId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreatePluginVersionRequest) =>
      api.post<PluginVersion>(`/api/v1/plugins/${pluginId}/versions`, data),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["plugins", pluginId, "versions"] }),
  });
}

export function useUpdatePluginVisibility(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateVisibilityRequest) =>
      api.put(`/api/v1/plugins/${id}/visibility`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}
```

- [ ] **Step 2: 创建插件列表页**

创建 `web/src/pages/plugins/plugin-list.tsx`：

```tsx
import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Plus, Trash2 } from "lucide-react";
import { usePlugins, useDeletePlugin } from "@/hooks/use-plugins";
import { PLUGIN_TYPE_LABELS, VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function PluginListPage() {
  const [cursor, setCursor] = useState<string | undefined>();
  const { data, isLoading } = usePlugins({ cursor, limit: 20 });
  const deletePlugin = useDeletePlugin();
  const navigate = useNavigate();

  return (
    <div className="p-6 space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Plugins</h1>
        <Button onClick={() => navigate("/plugins/new")}>
          <Plus className="mr-2 h-4 w-4" /> New Plugin
        </Button>
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Type</TableHead>
                <TableHead>Visibility</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((plugin) => (
                <TableRow key={plugin.id}>
                  <TableCell>
                    <Link
                      to={`/plugins/${plugin.id}`}
                      className="font-medium hover:underline"
                    >
                      {plugin.name}
                    </Link>
                  </TableCell>
                  <TableCell>
                    <Badge variant="secondary">
                      {PLUGIN_TYPE_LABELS[plugin.type]}
                    </Badge>
                  </TableCell>
                  <TableCell>{VISIBILITY_LABELS[plugin.visibility]}</TableCell>
                  <TableCell className="text-muted-foreground">
                    {formatTimestamp(plugin.createdAt)}
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => deletePlugin.mutate(plugin.id)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>

          {data?.pagination?.hasMore && (
            <div className="flex justify-center">
              <Button
                variant="outline"
                onClick={() => setCursor(data.pagination?.cursor)}
              >
                Load More
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
```

- [ ] **Step 3: 创建插件表单组件（创建 + 编辑共用）**

创建 `web/src/pages/plugins/plugin-form.tsx`：

```tsx
import { useState, useEffect } from "react";
import { useNavigate, useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  usePlugin,
  useCreatePlugin,
  useUpdatePlugin,
} from "@/hooks/use-plugins";
import { PluginType } from "@/types/api";
import { PLUGIN_TYPE_LABELS } from "@/lib/constants";
import { ApiClientError } from "@/lib/api-client";

export default function PluginFormPage() {
  const { id } = useParams<{ id: string }>();
  const isEdit = id !== undefined && id !== "new";
  const navigate = useNavigate();

  const { data: existing } = usePlugin(isEdit ? id! : "");
  const createPlugin = useCreatePlugin();
  const updatePlugin = useUpdatePlugin(id ?? "");

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [type, setType] = useState<PluginType>(PluginType.Skill);

  useEffect(() => {
    if (existing) {
      setName(existing.name);
      setDescription(existing.description);
      setType(existing.type);
    }
  }, [existing]);

  const mutation = isEdit ? updatePlugin : createPlugin;
  const error = mutation.error;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (isEdit) {
      updatePlugin.mutate(
        { name, description },
        { onSuccess: () => navigate(`/plugins/${id}`) }
      );
    } else {
      createPlugin.mutate(
        { name, description, type },
        { onSuccess: (plugin) => navigate(`/plugins/${plugin.id}`) }
      );
    }
  };

  return (
    <div className="p-6 max-w-2xl">
      <Card>
        <CardHeader>
          <CardTitle>{isEdit ? "Edit Plugin" : "New Plugin"}</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">Description</Label>
              <Textarea
                id="description"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                rows={3}
              />
            </div>
            {!isEdit && (
              <div className="space-y-2">
                <Label>Type</Label>
                <Select
                  value={String(type)}
                  onValueChange={(v) => setType(Number(v) as PluginType)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(PLUGIN_TYPE_LABELS).map(([val, label]) => (
                      <SelectItem key={val} value={val}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}
            {error && (
              <p className="text-sm text-destructive">
                {error instanceof ApiClientError
                  ? error.apiError.message
                  : "Operation failed"}
              </p>
            )}
            <div className="flex gap-2">
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? "Saving..." : "Save"}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={() => navigate(-1)}
              >
                Cancel
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 4: 创建插件详情页（含版本管理）**

创建 `web/src/pages/plugins/plugin-detail.tsx`：

```tsx
import { useState } from "react";
import { useParams, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Pencil, Eye, EyeOff } from "lucide-react";
import {
  usePlugin,
  usePluginVersions,
  useCreatePluginVersion,
  useUpdatePluginVisibility,
} from "@/hooks/use-plugins";
import { Visibility } from "@/types/api";
import { PLUGIN_TYPE_LABELS, VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function PluginDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: plugin, isLoading } = usePlugin(id!);
  const { data: versions } = usePluginVersions(id!);
  const createVersion = useCreatePluginVersion(id!);
  const updateVisibility = useUpdatePluginVisibility(id!);

  const [newContent, setNewContent] = useState("");
  const [showVersionForm, setShowVersionForm] = useState(false);

  if (isLoading || !plugin) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  const handleCreateVersion = () => {
    createVersion.mutate(
      { content: newContent },
      {
        onSuccess: () => {
          setNewContent("");
          setShowVersionForm(false);
        },
      }
    );
  };

  const toggleVisibility = () => {
    const next =
      plugin.visibility === Visibility.Private
        ? Visibility.Public
        : Visibility.Private;
    updateVisibility.mutate({ visibility: next });
  };

  return (
    <div className="p-6 space-y-6 max-w-4xl">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">{plugin.name}</h1>
          <p className="text-muted-foreground mt-1">{plugin.description}</p>
          <div className="flex gap-2 mt-2">
            <Badge variant="secondary">
              {PLUGIN_TYPE_LABELS[plugin.type]}
            </Badge>
            <Badge variant="outline">
              {VISIBILITY_LABELS[plugin.visibility]}
            </Badge>
          </div>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={toggleVisibility}>
            {plugin.visibility === Visibility.Private ? (
              <><Eye className="mr-2 h-4 w-4" /> Publish</>
            ) : (
              <><EyeOff className="mr-2 h-4 w-4" /> Make Private</>
            )}
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => navigate(`/plugins/${id}/edit`)}
          >
            <Pencil className="mr-2 h-4 w-4" /> Edit
          </Button>
        </div>
      </div>

      {/* Versions */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>Versions</CardTitle>
          <Button
            size="sm"
            onClick={() => setShowVersionForm(!showVersionForm)}
          >
            New Version
          </Button>
        </CardHeader>
        <CardContent className="space-y-4">
          {showVersionForm && (
            <div className="space-y-2 border rounded-md p-4">
              <Textarea
                placeholder="Enter plugin content..."
                value={newContent}
                onChange={(e) => setNewContent(e.target.value)}
                rows={8}
                className="font-mono text-sm"
              />
              <div className="flex gap-2">
                <Button
                  size="sm"
                  onClick={handleCreateVersion}
                  disabled={createVersion.isPending || !newContent.trim()}
                >
                  {createVersion.isPending ? "Creating..." : "Create"}
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => setShowVersionForm(false)}
                >
                  Cancel
                </Button>
              </div>
            </div>
          )}

          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Version</TableHead>
                <TableHead>Created</TableHead>
                <TableHead>Content Preview</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {versions?.map((v) => (
                <TableRow key={v.id}>
                  <TableCell className="font-medium">
                    v{v.versionNumber}
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    {formatTimestamp(v.createdAt)}
                  </TableCell>
                  <TableCell className="max-w-md truncate text-muted-foreground font-mono text-xs">
                    {v.content.slice(0, 120)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 5: 更新路由添加插件页面**

在 `web/src/App.tsx` 中 `<Route element={<AppLayout />}>` 内部，替换 plugins 占位路由为：

```tsx
import PluginListPage from "@/pages/plugins/plugin-list";
import PluginFormPage from "@/pages/plugins/plugin-form";
import PluginDetailPage from "@/pages/plugins/plugin-detail";

// 在 AppLayout 子路由中：
<Route path="/plugins" element={<PluginListPage />} />
<Route path="/plugins/new" element={<PluginFormPage />} />
<Route path="/plugins/:id" element={<PluginDetailPage />} />
<Route path="/plugins/:id/edit" element={<PluginFormPage />} />
```

- [ ] **Step 6: 验证编译**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
```

预期：无类型错误。

- [ ] **Step 7: 提交**

```bash
cd /home/xuhao/fireman
git add web/src/hooks/use-plugins.ts web/src/pages/plugins/ web/src/App.tsx
git commit -m "feat(web): add plugin management pages (list, create, edit, detail, versions)"
```

---

## Task 6: Agent 管理页面

**Files:**
- Create: `web/src/hooks/use-agents.ts`
- Create: `web/src/pages/agents/agent-list.tsx`
- Create: `web/src/pages/agents/agent-detail.tsx`
- Create: `web/src/pages/agents/agent-form.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建 Agent hooks**

创建 `web/src/hooks/use-agents.ts`：

```ts
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  Agent,
  AgentVersion,
  CreateAgentRequest,
  UpdateAgentRequest,
  CreateAgentVersionRequest,
  UpdateVisibilityRequest,
  CursorParams,
} from "@/types/api";

export function useAgents(params?: CursorParams) {
  return useQuery({
    queryKey: ["agents", params],
    queryFn: async () => {
      const res = await api.get<Agent[]>("/api/v1/agents", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useAgent(id: string) {
  return useQuery({
    queryKey: ["agents", id],
    queryFn: async () => {
      const res = await api.get<Agent>(`/api/v1/agents/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useAgentVersions(agentId: string) {
  return useQuery({
    queryKey: ["agents", agentId, "versions"],
    queryFn: async () => {
      const res = await api.get<AgentVersion[]>(
        `/api/v1/agents/${agentId}/versions`
      );
      return res.data ?? [];
    },
    enabled: !!agentId,
  });
}

export function useCreateAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreateAgentRequest) => {
      const res = await api.post<Agent>("/api/v1/agents", data);
      return res.data!;
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}

export function useUpdateAgent(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateAgentRequest) =>
      api.put(`/api/v1/agents/${id}`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}

export function useDeleteAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/agents/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}

export function useCreateAgentVersion(agentId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreateAgentVersionRequest) => {
      const res = await api.post<AgentVersion>(
        `/api/v1/agents/${agentId}/versions`,
        data
      );
      return res.data!;
    },
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["agents", agentId, "versions"] }),
  });
}

export function useUpdateAgentVisibility(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateVisibilityRequest) =>
      api.put(`/api/v1/agents/${id}/visibility`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}
```

- [ ] **Step 2: 创建 Agent 列表页**

创建 `web/src/pages/agents/agent-list.tsx`：

```tsx
import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Plus, Trash2 } from "lucide-react";
import { useAgents, useDeleteAgent } from "@/hooks/use-agents";
import { VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function AgentListPage() {
  const [cursor, setCursor] = useState<string | undefined>();
  const { data, isLoading } = useAgents({ cursor, limit: 20 });
  const deleteAgent = useDeleteAgent();
  const navigate = useNavigate();

  return (
    <div className="p-6 space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Agents</h1>
        <Button onClick={() => navigate("/agents/new")}>
          <Plus className="mr-2 h-4 w-4" /> New Agent
        </Button>
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Description</TableHead>
                <TableHead>Visibility</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((agent) => (
                <TableRow key={agent.id}>
                  <TableCell>
                    <Link
                      to={`/agents/${agent.id}`}
                      className="font-medium hover:underline"
                    >
                      {agent.icon && <span className="mr-2">{agent.icon}</span>}
                      {agent.name}
                    </Link>
                  </TableCell>
                  <TableCell className="max-w-xs truncate text-muted-foreground">
                    {agent.description}
                  </TableCell>
                  <TableCell>{VISIBILITY_LABELS[agent.visibility]}</TableCell>
                  <TableCell className="text-muted-foreground">
                    {formatTimestamp(agent.createdAt)}
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => deleteAgent.mutate(agent.id)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>

          {data?.pagination?.hasMore && (
            <div className="flex justify-center">
              <Button
                variant="outline"
                onClick={() => setCursor(data.pagination?.cursor)}
              >
                Load More
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
```

- [ ] **Step 3: 创建 Agent 表单页面**

创建 `web/src/pages/agents/agent-form.tsx`：

```tsx
import { useState, useEffect } from "react";
import { useNavigate, useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useAgent, useCreateAgent, useUpdateAgent } from "@/hooks/use-agents";
import { ApiClientError } from "@/lib/api-client";

export default function AgentFormPage() {
  const { id } = useParams<{ id: string }>();
  const isEdit = id !== undefined && id !== "new";
  const navigate = useNavigate();

  const { data: existing } = useAgent(isEdit ? id! : "");
  const createAgent = useCreateAgent();
  const updateAgent = useUpdateAgent(id ?? "");

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [icon, setIcon] = useState("");

  useEffect(() => {
    if (existing) {
      setName(existing.name);
      setDescription(existing.description);
      setIcon(existing.icon);
    }
  }, [existing]);

  const mutation = isEdit ? updateAgent : createAgent;
  const error = mutation.error;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (isEdit) {
      updateAgent.mutate(
        { name, description, icon },
        { onSuccess: () => navigate(`/agents/${id}`) }
      );
    } else {
      createAgent.mutate(
        { name, description, icon },
        { onSuccess: (agent) => navigate(`/agents/${agent.id}`) }
      );
    }
  };

  return (
    <div className="p-6 max-w-2xl">
      <Card>
        <CardHeader>
          <CardTitle>{isEdit ? "Edit Agent" : "New Agent"}</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="icon">Icon (emoji or URL)</Label>
              <Input
                id="icon"
                value={icon}
                onChange={(e) => setIcon(e.target.value)}
                placeholder="e.g. 🤖"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">Description</Label>
              <Textarea
                id="description"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                rows={3}
              />
            </div>
            {error && (
              <p className="text-sm text-destructive">
                {error instanceof ApiClientError
                  ? error.apiError.message
                  : "Operation failed"}
              </p>
            )}
            <div className="flex gap-2">
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? "Saving..." : "Save"}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={() => navigate(-1)}
              >
                Cancel
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 4: 创建 Agent 详情页（含版本管理 + 插件绑定）**

创建 `web/src/pages/agents/agent-detail.tsx`：

```tsx
import { useState } from "react";
import { useParams, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Pencil, Eye, EyeOff } from "lucide-react";
import {
  useAgent,
  useAgentVersions,
  useCreateAgentVersion,
  useUpdateAgentVisibility,
} from "@/hooks/use-agents";
import { Visibility } from "@/types/api";
import { VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function AgentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: agent, isLoading } = useAgent(id!);
  const { data: versions } = useAgentVersions(id!);
  const createVersion = useCreateAgentVersion(id!);
  const updateVisibility = useUpdateAgentVisibility(id!);

  const [showVersionForm, setShowVersionForm] = useState(false);
  const [systemPrompt, setSystemPrompt] = useState("");
  const [pluginVersionIdsStr, setPluginVersionIdsStr] = useState("");

  if (isLoading || !agent) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  const handleCreateVersion = () => {
    const pluginVersionIds = pluginVersionIdsStr
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
    createVersion.mutate(
      { systemPrompt, pluginVersionIds },
      {
        onSuccess: () => {
          setSystemPrompt("");
          setPluginVersionIdsStr("");
          setShowVersionForm(false);
        },
      }
    );
  };

  const toggleVisibility = () => {
    const next =
      agent.visibility === Visibility.Private
        ? Visibility.Public
        : Visibility.Private;
    updateVisibility.mutate({ visibility: next });
  };

  return (
    <div className="p-6 space-y-6 max-w-4xl">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">
            {agent.icon && <span className="mr-2">{agent.icon}</span>}
            {agent.name}
          </h1>
          <p className="text-muted-foreground mt-1">{agent.description}</p>
          <Badge variant="outline" className="mt-2">
            {VISIBILITY_LABELS[agent.visibility]}
          </Badge>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={toggleVisibility}>
            {agent.visibility === Visibility.Private ? (
              <><Eye className="mr-2 h-4 w-4" /> Publish</>
            ) : (
              <><EyeOff className="mr-2 h-4 w-4" /> Make Private</>
            )}
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => navigate(`/agents/${id}/edit`)}
          >
            <Pencil className="mr-2 h-4 w-4" /> Edit
          </Button>
        </div>
      </div>

      {/* Versions */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>Versions</CardTitle>
          <Button
            size="sm"
            onClick={() => setShowVersionForm(!showVersionForm)}
          >
            New Version
          </Button>
        </CardHeader>
        <CardContent className="space-y-4">
          {showVersionForm && (
            <div className="space-y-3 border rounded-md p-4">
              <div className="space-y-2">
                <Label>System Prompt</Label>
                <Textarea
                  placeholder="Enter system prompt..."
                  value={systemPrompt}
                  onChange={(e) => setSystemPrompt(e.target.value)}
                  rows={6}
                  className="font-mono text-sm"
                />
              </div>
              <div className="space-y-2">
                <Label>Plugin Version IDs (comma-separated)</Label>
                <Input
                  placeholder="e.g. id1, id2, id3"
                  value={pluginVersionIdsStr}
                  onChange={(e) => setPluginVersionIdsStr(e.target.value)}
                />
              </div>
              <div className="flex gap-2">
                <Button
                  size="sm"
                  onClick={handleCreateVersion}
                  disabled={createVersion.isPending || !systemPrompt.trim()}
                >
                  {createVersion.isPending ? "Creating..." : "Create"}
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => setShowVersionForm(false)}
                >
                  Cancel
                </Button>
              </div>
            </div>
          )}

          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Version</TableHead>
                <TableHead>Plugins</TableHead>
                <TableHead>Created</TableHead>
                <TableHead>Prompt Preview</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {versions?.map((v) => (
                <TableRow key={v.id}>
                  <TableCell className="font-medium">
                    v{v.versionNumber}
                  </TableCell>
                  <TableCell>
                    <Badge variant="secondary">
                      {v.pluginVersionIds.length} plugins
                    </Badge>
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    {formatTimestamp(v.createdAt)}
                  </TableCell>
                  <TableCell className="max-w-md truncate text-muted-foreground font-mono text-xs">
                    {v.systemPrompt.slice(0, 100)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 5: 更新路由添加 Agent 页面**

在 `web/src/App.tsx` 中添加 Agent 路由：

```tsx
import AgentListPage from "@/pages/agents/agent-list";
import AgentFormPage from "@/pages/agents/agent-form";
import AgentDetailPage from "@/pages/agents/agent-detail";

// 在 AppLayout 子路由中：
<Route path="/agents" element={<AgentListPage />} />
<Route path="/agents/new" element={<AgentFormPage />} />
<Route path="/agents/:id" element={<AgentDetailPage />} />
<Route path="/agents/:id/edit" element={<AgentFormPage />} />
```

- [ ] **Step 6: 验证编译**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
```

- [ ] **Step 7: 提交**

```bash
cd /home/xuhao/fireman
git add web/src/hooks/use-agents.ts web/src/pages/agents/ web/src/App.tsx
git commit -m "feat(web): add agent management pages (list, create, edit, detail, versions)"
```

---

## Task 7: 环境变量设置页面

**Files:**
- Create: `web/src/hooks/use-env-vars.ts`
- Create: `web/src/pages/settings/env-vars.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建环境变量 hooks**

创建 `web/src/hooks/use-env-vars.ts`：

```ts
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  EnvVar,
  CreateEnvVarRequest,
  UpdateEnvVarRequest,
} from "@/types/api";

export function useEnvVars() {
  return useQuery({
    queryKey: ["env-vars"],
    queryFn: async () => {
      const res = await api.get<EnvVar[]>("/api/v1/env-vars");
      return res.data ?? [];
    },
  });
}

export function useCreateEnvVar() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateEnvVarRequest) =>
      api.post<EnvVar>("/api/v1/env-vars", data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["env-vars"] }),
  });
}

export function useUpdateEnvVar(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateEnvVarRequest) =>
      api.put(`/api/v1/env-vars/${id}`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["env-vars"] }),
  });
}

export function useDeleteEnvVar() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/env-vars/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["env-vars"] }),
  });
}
```

- [ ] **Step 2: 创建环境变量管理页**

创建 `web/src/pages/settings/env-vars.tsx`：

```tsx
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Plus, Trash2 } from "lucide-react";
import {
  useEnvVars,
  useCreateEnvVar,
  useDeleteEnvVar,
} from "@/hooks/use-env-vars";
import { ApiClientError } from "@/lib/api-client";

export default function EnvVarsPage() {
  const { data: envVars, isLoading } = useEnvVars();
  const createEnvVar = useCreateEnvVar();
  const deleteEnvVar = useDeleteEnvVar();

  const [showForm, setShowForm] = useState(false);
  const [key, setKey] = useState("");
  const [value, setValue] = useState("");
  const [scope, setScope] = useState("0");

  const handleCreate = () => {
    createEnvVar.mutate(
      { key, value, scope: Number(scope) },
      {
        onSuccess: () => {
          setKey("");
          setValue("");
          setScope("0");
          setShowForm(false);
        },
      }
    );
  };

  return (
    <div className="p-6 space-y-6 max-w-4xl">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Settings</h1>
          <p className="text-muted-foreground mt-1">
            Manage environment variables injected into task sandboxes
          </p>
        </div>
        <Button onClick={() => setShowForm(!showForm)}>
          <Plus className="mr-2 h-4 w-4" /> Add Variable
        </Button>
      </div>

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>New Environment Variable</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label htmlFor="key">Key</Label>
                <Input
                  id="key"
                  placeholder="e.g. ANTHROPIC_API_KEY"
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="value">Value</Label>
                <Input
                  id="value"
                  type="password"
                  placeholder="Value"
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label>Scope</Label>
              <Select value={scope} onValueChange={setScope}>
                <SelectTrigger className="w-48">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">Global</SelectItem>
                  <SelectItem value="1">Per-Task</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {createEnvVar.error && (
              <p className="text-sm text-destructive">
                {createEnvVar.error instanceof ApiClientError
                  ? createEnvVar.error.apiError.message
                  : "Failed to create"}
              </p>
            )}
            <div className="flex gap-2">
              <Button
                onClick={handleCreate}
                disabled={createEnvVar.isPending || !key.trim() || !value.trim()}
              >
                {createEnvVar.isPending ? "Creating..." : "Create"}
              </Button>
              <Button variant="outline" onClick={() => setShowForm(false)}>
                Cancel
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Key</TableHead>
              <TableHead>Value</TableHead>
              <TableHead>Scope</TableHead>
              <TableHead>Created</TableHead>
              <TableHead className="w-16" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {envVars?.map((ev) => (
              <TableRow key={ev.id}>
                <TableCell className="font-mono font-medium">{ev.key}</TableCell>
                <TableCell className="font-mono text-muted-foreground">
                  {ev.maskedValue}
                </TableCell>
                <TableCell>{ev.scope === "0" ? "Global" : "Per-Task"}</TableCell>
                <TableCell className="text-muted-foreground">
                  {ev.createdAt}
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => deleteEnvVar.mutate(ev.id)}
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  );
}
```

- [ ] **Step 3: 更新路由**

在 `web/src/App.tsx` 中替换 settings 占位：

```tsx
import EnvVarsPage from "@/pages/settings/env-vars";

<Route path="/settings" element={<EnvVarsPage />} />
```

- [ ] **Step 4: 验证编译并提交**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
cd /home/xuhao/fireman
git add web/src/hooks/use-env-vars.ts web/src/pages/settings/ web/src/App.tsx
git commit -m "feat(web): add environment variable settings page"
```

---

## Task 8: 市场页面

**Files:**
- Create: `web/src/hooks/use-marketplace.ts`
- Create: `web/src/pages/marketplace/marketplace-plugins.tsx`
- Create: `web/src/pages/marketplace/marketplace-agents.tsx`
- Create: `web/src/pages/marketplace/marketplace-plugin-detail.tsx`
- Create: `web/src/pages/marketplace/marketplace-agent-detail.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建市场 hooks**

创建 `web/src/hooks/use-marketplace.ts`：

```ts
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  MarketplacePlugin,
  MarketplacePluginDetail,
  MarketplaceAgent,
  MarketplaceAgentDetail,
  MarketplacePluginParams,
  OffsetParams,
  InstallRequest,
} from "@/types/api";

export function useMarketplacePlugins(params?: MarketplacePluginParams) {
  return useQuery({
    queryKey: ["marketplace", "plugins", params],
    queryFn: async () => {
      const res = await api.get<MarketplacePlugin[]>(
        "/api/v1/marketplace/plugins",
        params
      );
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useMarketplacePlugin(id: string) {
  return useQuery({
    queryKey: ["marketplace", "plugins", id],
    queryFn: async () => {
      const res = await api.get<MarketplacePluginDetail>(
        `/api/v1/marketplace/plugins/${id}`
      );
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useMarketplaceAgents(params?: OffsetParams) {
  return useQuery({
    queryKey: ["marketplace", "agents", params],
    queryFn: async () => {
      const res = await api.get<MarketplaceAgent[]>(
        "/api/v1/marketplace/agents",
        params
      );
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useMarketplaceAgent(id: string) {
  return useQuery({
    queryKey: ["marketplace", "agents", id],
    queryFn: async () => {
      const res = await api.get<MarketplaceAgentDetail>(
        `/api/v1/marketplace/agents/${id}`
      );
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useInstallPlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: InstallRequest }) =>
      api.post(`/api/v1/marketplace/plugins/${id}/install`, data),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["marketplace", "plugins"] }),
  });
}

export function useUninstallPlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      api.delete(`/api/v1/marketplace/plugins/${id}/install`),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["marketplace", "plugins"] }),
  });
}

export function useInstallAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: InstallRequest }) =>
      api.post(`/api/v1/marketplace/agents/${id}/install`, data),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["marketplace", "agents"] }),
  });
}

export function useUninstallAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      api.delete(`/api/v1/marketplace/agents/${id}/install`),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["marketplace", "agents"] }),
  });
}
```

- [ ] **Step 2: 创建市场插件列表页**

创建 `web/src/pages/marketplace/marketplace-plugins.tsx`：

```tsx
import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Card, CardContent } from "@/components/ui/card";
import { Search, Download, Check } from "lucide-react";
import { useMarketplacePlugins } from "@/hooks/use-marketplace";
import { PluginType } from "@/types/api";
import { PLUGIN_TYPE_LABELS } from "@/lib/constants";

export default function MarketplacePluginsPage() {
  const [search, setSearch] = useState("");
  const [type, setType] = useState<string>("all");
  const [offset, setOffset] = useState(0);
  const limit = 20;

  const params = {
    search: search || undefined,
    type: type !== "all" ? Number(type) : undefined,
    offset,
    limit,
  };
  const { data, isLoading } = useMarketplacePlugins(params);

  return (
    <div className="space-y-4">
      {/* Search + Filter */}
      <div className="flex gap-3">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Search plugins..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setOffset(0);
            }}
            className="pl-10"
          />
        </div>
        <Select
          value={type}
          onValueChange={(v) => {
            setType(v);
            setOffset(0);
          }}
        >
          <SelectTrigger className="w-36">
            <SelectValue placeholder="All types" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All types</SelectItem>
            {Object.entries(PLUGIN_TYPE_LABELS).map(([val, label]) => (
              <SelectItem key={val} value={val}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Grid */}
      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {data?.data.map((plugin) => (
            <Link key={plugin.id} to={`/marketplace/plugins/${plugin.id}`}>
              <Card className="hover:border-primary transition-colors h-full">
                <CardContent className="pt-4 space-y-2">
                  <div className="flex items-start justify-between">
                    <h3 className="font-medium">{plugin.name}</h3>
                    {plugin.installed && (
                      <Badge variant="secondary" className="ml-2">
                        <Check className="mr-1 h-3 w-3" /> Installed
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-muted-foreground line-clamp-2">
                    {plugin.description}
                  </p>
                  <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant="outline">
                      {PLUGIN_TYPE_LABELS[plugin.type]}
                    </Badge>
                    <span className="flex items-center gap-1">
                      <Download className="h-3 w-3" />
                      {plugin.installCount}
                    </span>
                  </div>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      )}

      {/* Pagination */}
      {data?.pagination && (
        <div className="flex items-center justify-between">
          <span className="text-sm text-muted-foreground">
            {data.pagination.total} total
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - limit))}
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={!data.pagination.hasMore}
              onClick={() => setOffset(offset + limit)}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
```

- [ ] **Step 3: 创建市场 Agent 列表页**

创建 `web/src/pages/marketplace/marketplace-agents.tsx`：

```tsx
import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Search, Download, Check } from "lucide-react";
import { useMarketplaceAgents } from "@/hooks/use-marketplace";

export default function MarketplaceAgentsPage() {
  const [search, setSearch] = useState("");
  const [offset, setOffset] = useState(0);
  const limit = 20;

  const { data, isLoading } = useMarketplaceAgents({
    search: search || undefined,
    offset,
    limit,
  });

  return (
    <div className="space-y-4">
      <div className="relative">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
        <Input
          placeholder="Search agents..."
          value={search}
          onChange={(e) => {
            setSearch(e.target.value);
            setOffset(0);
          }}
          className="pl-10"
        />
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {data?.data.map((agent) => (
            <Link key={agent.id} to={`/marketplace/agents/${agent.id}`}>
              <Card className="hover:border-primary transition-colors h-full">
                <CardContent className="pt-4 space-y-2">
                  <div className="flex items-start justify-between">
                    <h3 className="font-medium">
                      {agent.icon && (
                        <span className="mr-2">{agent.icon}</span>
                      )}
                      {agent.name}
                    </h3>
                    {agent.installed && (
                      <Badge variant="secondary" className="ml-2">
                        <Check className="mr-1 h-3 w-3" /> Installed
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-muted-foreground line-clamp-2">
                    {agent.description}
                  </p>
                  <span className="flex items-center gap-1 text-xs text-muted-foreground">
                    <Download className="h-3 w-3" />
                    {agent.installCount}
                  </span>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      )}

      {data?.pagination && (
        <div className="flex items-center justify-between">
          <span className="text-sm text-muted-foreground">
            {data.pagination.total} total
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - limit))}
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={!data.pagination.hasMore}
              onClick={() => setOffset(offset + limit)}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
```

- [ ] **Step 4: 创建市场插件详情页（含安装/卸载）**

创建 `web/src/pages/marketplace/marketplace-plugin-detail.tsx`：

```tsx
import { useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Download, Trash2 } from "lucide-react";
import { useState } from "react";
import {
  useMarketplacePlugin,
  useInstallPlugin,
  useUninstallPlugin,
} from "@/hooks/use-marketplace";
import { PLUGIN_TYPE_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function MarketplacePluginDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: plugin, isLoading } = useMarketplacePlugin(id!);
  const installPlugin = useInstallPlugin();
  const uninstallPlugin = useUninstallPlugin();

  const [selectedVersionId, setSelectedVersionId] = useState<string>("");

  if (isLoading || !plugin) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  // Default to latest version
  const latestVersionId =
    selectedVersionId ||
    (plugin.versions.length > 0
      ? plugin.versions[plugin.versions.length - 1].id
      : "");

  const handleInstall = () => {
    installPlugin.mutate({ id: id!, data: { versionId: latestVersionId } });
  };

  return (
    <div className="p-6 space-y-6 max-w-3xl">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">{plugin.name}</h1>
          <p className="text-muted-foreground mt-1">{plugin.description}</p>
          <div className="flex gap-2 mt-2">
            <Badge variant="secondary">
              {PLUGIN_TYPE_LABELS[plugin.type]}
            </Badge>
            <span className="flex items-center gap-1 text-sm text-muted-foreground">
              <Download className="h-4 w-4" />
              {plugin.installCount} installs
            </span>
          </div>
        </div>

        <div className="flex gap-2 items-center">
          {plugin.installed ? (
            <Button
              variant="destructive"
              size="sm"
              onClick={() => uninstallPlugin.mutate(id!)}
              disabled={uninstallPlugin.isPending}
            >
              <Trash2 className="mr-2 h-4 w-4" />
              {uninstallPlugin.isPending ? "Uninstalling..." : "Uninstall"}
            </Button>
          ) : (
            <>
              <Select
                value={latestVersionId}
                onValueChange={setSelectedVersionId}
              >
                <SelectTrigger className="w-28">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {plugin.versions.map((v) => (
                    <SelectItem key={v.id} value={v.id}>
                      v{v.versionNumber}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Button
                size="sm"
                onClick={handleInstall}
                disabled={installPlugin.isPending || !latestVersionId}
              >
                <Download className="mr-2 h-4 w-4" />
                {installPlugin.isPending ? "Installing..." : "Install"}
              </Button>
            </>
          )}
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Versions</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-2">
            {plugin.versions.map((v) => (
              <div
                key={v.id}
                className="flex items-center justify-between py-2 border-b last:border-0"
              >
                <span className="font-medium">v{v.versionNumber}</span>
                <span className="text-sm text-muted-foreground">
                  {formatTimestamp(v.createdAt)}
                </span>
                {plugin.installedVersionId === v.id && (
                  <Badge variant="secondary">Current</Badge>
                )}
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 5: 创建市场 Agent 详情页（含安装/卸载）**

创建 `web/src/pages/marketplace/marketplace-agent-detail.tsx`：

```tsx
import { useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Download, Trash2 } from "lucide-react";
import { useState } from "react";
import {
  useMarketplaceAgent,
  useInstallAgent,
  useUninstallAgent,
} from "@/hooks/use-marketplace";
import { formatTimestamp } from "@/lib/utils";

export default function MarketplaceAgentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: agent, isLoading } = useMarketplaceAgent(id!);
  const installAgent = useInstallAgent();
  const uninstallAgent = useUninstallAgent();

  const [selectedVersionId, setSelectedVersionId] = useState<string>("");

  if (isLoading || !agent) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  const latestVersionId =
    selectedVersionId ||
    (agent.versions.length > 0
      ? agent.versions[agent.versions.length - 1].id
      : "");

  const handleInstall = () => {
    installAgent.mutate({ id: id!, data: { versionId: latestVersionId } });
  };

  return (
    <div className="p-6 space-y-6 max-w-3xl">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">
            {agent.icon && <span className="mr-2">{agent.icon}</span>}
            {agent.name}
          </h1>
          <p className="text-muted-foreground mt-1">{agent.description}</p>
          <span className="flex items-center gap-1 text-sm text-muted-foreground mt-2">
            <Download className="h-4 w-4" />
            {agent.installCount} installs
          </span>
        </div>

        <div className="flex gap-2 items-center">
          {agent.installed ? (
            <Button
              variant="destructive"
              size="sm"
              onClick={() => uninstallAgent.mutate(id!)}
              disabled={uninstallAgent.isPending}
            >
              <Trash2 className="mr-2 h-4 w-4" />
              {uninstallAgent.isPending ? "Uninstalling..." : "Uninstall"}
            </Button>
          ) : (
            <>
              <Select
                value={latestVersionId}
                onValueChange={setSelectedVersionId}
              >
                <SelectTrigger className="w-28">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {agent.versions.map((v) => (
                    <SelectItem key={v.id} value={v.id}>
                      v{v.versionNumber}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Button
                size="sm"
                onClick={handleInstall}
                disabled={installAgent.isPending || !latestVersionId}
              >
                <Download className="mr-2 h-4 w-4" />
                {installAgent.isPending ? "Installing..." : "Install"}
              </Button>
            </>
          )}
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Versions</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-2">
            {agent.versions.map((v) => (
              <div
                key={v.id}
                className="flex items-center justify-between py-2 border-b last:border-0"
              >
                <span className="font-medium">v{v.versionNumber}</span>
                <span className="text-sm text-muted-foreground">
                  {formatTimestamp(v.createdAt)}
                </span>
                {agent.installedVersionId === v.id && (
                  <Badge variant="secondary">Current</Badge>
                )}
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
```

- [ ] **Step 6: 更新路由 — 市场页使用 Tabs 切换插件/Agent**

修改 `web/src/App.tsx`，市场路由部分：

```tsx
import MarketplacePluginsPage from "@/pages/marketplace/marketplace-plugins";
import MarketplaceAgentsPage from "@/pages/marketplace/marketplace-agents";
import MarketplacePluginDetailPage from "@/pages/marketplace/marketplace-plugin-detail";
import MarketplaceAgentDetailPage from "@/pages/marketplace/marketplace-agent-detail";

// 创建一个 MarketplaceLayout 包裹 Tabs：
// web/src/pages/marketplace/marketplace-layout.tsx

import { Outlet, useLocation, useNavigate } from "react-router";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";

export default function MarketplaceLayout() {
  const location = useLocation();
  const navigate = useNavigate();
  const isAgents = location.pathname.includes("/marketplace/agents");
  const isDetail =
    location.pathname.match(/\/marketplace\/(plugins|agents)\/[^/]+$/);

  // Detail pages render directly without tabs
  if (isDetail) return <Outlet />;

  return (
    <div className="p-6 space-y-4">
      <h1 className="text-2xl font-semibold">Marketplace</h1>
      <Tabs
        value={isAgents ? "agents" : "plugins"}
        onValueChange={(v) => navigate(`/marketplace/${v}`)}
      >
        <TabsList>
          <TabsTrigger value="plugins">Plugins</TabsTrigger>
          <TabsTrigger value="agents">Agents</TabsTrigger>
        </TabsList>
      </Tabs>
      <Outlet />
    </div>
  );
}
```

路由配置：

```tsx
import MarketplaceLayout from "@/pages/marketplace/marketplace-layout";

<Route path="/marketplace" element={<MarketplaceLayout />}>
  <Route index element={<Navigate to="/marketplace/plugins" replace />} />
  <Route path="plugins" element={<MarketplacePluginsPage />} />
  <Route path="agents" element={<MarketplaceAgentsPage />} />
  <Route path="plugins/:id" element={<MarketplacePluginDetailPage />} />
  <Route path="agents/:id" element={<MarketplaceAgentDetailPage />} />
</Route>
```

- [ ] **Step 7: 验证编译并提交**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
cd /home/xuhao/fireman
git add web/src/hooks/use-marketplace.ts web/src/pages/marketplace/ web/src/App.tsx
git commit -m "feat(web): add marketplace pages (plugin/agent list, detail, install/uninstall)"
```

---

## Task 9: 任务列表页 + 创建对话框

**Files:**
- Create: `web/src/hooks/use-tasks.ts`
- Create: `web/src/pages/tasks/task-list.tsx`
- Create: `web/src/pages/tasks/task-create-dialog.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: 创建任务 hooks**

创建 `web/src/hooks/use-tasks.ts`：

```ts
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  Task,
  CreateTaskRequest,
  CursorParams,
} from "@/types/api";

export function useTasks(params?: CursorParams) {
  return useQuery({
    queryKey: ["tasks", params],
    queryFn: async () => {
      const res = await api.get<Task[]>("/api/v1/tasks", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useTask(id: string) {
  return useQuery({
    queryKey: ["tasks", id],
    queryFn: async () => {
      const res = await api.get<Task>(`/api/v1/tasks/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useCreateTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreateTaskRequest) => {
      const res = await api.post<Task>("/api/v1/tasks", data);
      return res.data!;
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });
}

export function useDeleteTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/tasks/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });
}

export function useStartTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.post(`/api/v1/tasks/${id}/start`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });
}

export function usePauseTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.post(`/api/v1/tasks/${id}/pause`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });
}

export function useResumeTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.post(`/api/v1/tasks/${id}/resume`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });
}

export function useStopTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.post(`/api/v1/tasks/${id}/stop`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["tasks"] }),
  });
}
```

- [ ] **Step 2: 创建任务创建对话框**

创建 `web/src/pages/tasks/task-create-dialog.tsx`：

```tsx
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Plus } from "lucide-react";
import { useCreateTask } from "@/hooks/use-tasks";
import { ApiClientError } from "@/lib/api-client";

interface Props {
  onCreated?: (taskId: string) => void;
}

export function TaskCreateDialog({ onCreated }: Props) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [agentVersionId, setAgentVersionId] = useState("");
  const [pluginVersionIdsStr, setPluginVersionIdsStr] = useState("");
  const createTask = useCreateTask();

  const handleCreate = () => {
    const pluginVersionIds = pluginVersionIdsStr
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
    createTask.mutate(
      { name, agentVersionId, pluginVersionIds },
      {
        onSuccess: (task) => {
          setOpen(false);
          setName("");
          setAgentVersionId("");
          setPluginVersionIdsStr("");
          onCreated?.(task.id);
        },
      }
    );
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button>
          <Plus className="mr-2 h-4 w-4" /> New Task
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Create Task</DialogTitle>
        </DialogHeader>
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="task-name">Task Name</Label>
            <Input
              id="task-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Build HTTP server"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="agent-version-id">Agent Version ID</Label>
            <Input
              id="agent-version-id"
              value={agentVersionId}
              onChange={(e) => setAgentVersionId(e.target.value)}
              placeholder="UUID of the agent version"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="plugin-ids">
              Additional Plugin Version IDs (comma-separated, optional)
            </Label>
            <Input
              id="plugin-ids"
              value={pluginVersionIdsStr}
              onChange={(e) => setPluginVersionIdsStr(e.target.value)}
              placeholder="e.g. id1, id2"
            />
          </div>
          {createTask.error && (
            <p className="text-sm text-destructive">
              {createTask.error instanceof ApiClientError
                ? createTask.error.apiError.message
                : "Failed to create task"}
            </p>
          )}
          <Button
            onClick={handleCreate}
            disabled={createTask.isPending || !name.trim() || !agentVersionId.trim()}
            className="w-full"
          >
            {createTask.isPending ? "Creating..." : "Create Task"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
```

- [ ] **Step 3: 创建任务列表页**

创建 `web/src/pages/tasks/task-list.tsx`：

```tsx
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Play, Pause, Square, RotateCw, Trash2 } from "lucide-react";
import {
  useTasks,
  useDeleteTask,
  useStartTask,
  usePauseTask,
  useResumeTask,
  useStopTask,
} from "@/hooks/use-tasks";
import { TaskCreateDialog } from "./task-create-dialog";
import { TaskStatus } from "@/types/api";
import { TASK_STATUS_LABELS, TASK_STATUS_COLORS } from "@/lib/constants";
import { cn, formatTimestamp } from "@/lib/utils";

export default function TaskListPage() {
  const [cursor, setCursor] = useState<string | undefined>();
  const { data, isLoading } = useTasks({ cursor, limit: 20 });
  const deleteTask = useDeleteTask();
  const startTask = useStartTask();
  const pauseTask = usePauseTask();
  const resumeTask = useResumeTask();
  const stopTask = useStopTask();

  return (
    <div className="p-6 space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Tasks</h1>
        <TaskCreateDialog />
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead>Actions</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((task) => (
                <TableRow key={task.id}>
                  <TableCell className="font-medium">{task.name}</TableCell>
                  <TableCell>
                    <Badge
                      className={cn(
                        "text-xs",
                        TASK_STATUS_COLORS[task.status]
                      )}
                    >
                      {TASK_STATUS_LABELS[task.status]}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    {formatTimestamp(task.createdAt)}
                  </TableCell>
                  <TableCell>
                    <div className="flex gap-1">
                      {task.status === TaskStatus.Pending && (
                        <Button
                          variant="ghost"
                          size="icon"
                          title="Start"
                          onClick={() => startTask.mutate(task.id)}
                        >
                          <Play className="h-4 w-4" />
                        </Button>
                      )}
                      {task.status === TaskStatus.Running && (
                        <>
                          <Button
                            variant="ghost"
                            size="icon"
                            title="Pause"
                            onClick={() => pauseTask.mutate(task.id)}
                          >
                            <Pause className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            title="Stop"
                            onClick={() => stopTask.mutate(task.id)}
                          >
                            <Square className="h-4 w-4" />
                          </Button>
                        </>
                      )}
                      {task.status === TaskStatus.Paused && (
                        <Button
                          variant="ghost"
                          size="icon"
                          title="Resume"
                          onClick={() => resumeTask.mutate(task.id)}
                        >
                          <RotateCw className="h-4 w-4" />
                        </Button>
                      )}
                    </div>
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => deleteTask.mutate(task.id)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>

          {data?.pagination?.hasMore && (
            <div className="flex justify-center">
              <Button
                variant="outline"
                onClick={() => setCursor(data.pagination?.cursor)}
              >
                Load More
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
```

- [ ] **Step 4: 更新路由**

在 `web/src/App.tsx` 中替换 tasks 占位：

```tsx
import TaskListPage from "@/pages/tasks/task-list";

<Route path="/tasks" element={<TaskListPage />} />
```

- [ ] **Step 5: 验证编译并提交**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
cd /home/xuhao/fireman
git add web/src/hooks/use-tasks.ts web/src/pages/tasks/ web/src/App.tsx
git commit -m "feat(web): add task list page with lifecycle controls and create dialog"
```

---

## Task 10: 最终路由整合 + API 代理配置

**Files:**
- Modify: `web/src/App.tsx` (最终完整版本)

- [ ] **Step 1: 编写完整 App.tsx 路由配置**

替换 `web/src/App.tsx` 为最终版：

```tsx
import { BrowserRouter, Routes, Route, Navigate } from "react-router";
import { AuthGuard } from "@/components/auth-guard";
import { AppLayout } from "@/components/app-layout";

// Auth
import LoginPage from "@/pages/login";
import RegisterPage from "@/pages/register";

// Plugins
import PluginListPage from "@/pages/plugins/plugin-list";
import PluginFormPage from "@/pages/plugins/plugin-form";
import PluginDetailPage from "@/pages/plugins/plugin-detail";

// Agents
import AgentListPage from "@/pages/agents/agent-list";
import AgentFormPage from "@/pages/agents/agent-form";
import AgentDetailPage from "@/pages/agents/agent-detail";

// Tasks
import TaskListPage from "@/pages/tasks/task-list";

// Marketplace
import MarketplaceLayout from "@/pages/marketplace/marketplace-layout";
import MarketplacePluginsPage from "@/pages/marketplace/marketplace-plugins";
import MarketplaceAgentsPage from "@/pages/marketplace/marketplace-agents";
import MarketplacePluginDetailPage from "@/pages/marketplace/marketplace-plugin-detail";
import MarketplaceAgentDetailPage from "@/pages/marketplace/marketplace-agent-detail";

// Settings
import EnvVarsPage from "@/pages/settings/env-vars";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        {/* Public routes */}
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />

        {/* Protected routes */}
        <Route element={<AuthGuard />}>
          <Route element={<AppLayout />}>
            <Route index element={<Navigate to="/tasks" replace />} />

            {/* Tasks */}
            <Route path="/tasks" element={<TaskListPage />} />

            {/* Plugins */}
            <Route path="/plugins" element={<PluginListPage />} />
            <Route path="/plugins/new" element={<PluginFormPage />} />
            <Route path="/plugins/:id" element={<PluginDetailPage />} />
            <Route path="/plugins/:id/edit" element={<PluginFormPage />} />

            {/* Agents */}
            <Route path="/agents" element={<AgentListPage />} />
            <Route path="/agents/new" element={<AgentFormPage />} />
            <Route path="/agents/:id" element={<AgentDetailPage />} />
            <Route path="/agents/:id/edit" element={<AgentFormPage />} />

            {/* Marketplace */}
            <Route path="/marketplace" element={<MarketplaceLayout />}>
              <Route
                index
                element={<Navigate to="/marketplace/plugins" replace />}
              />
              <Route path="plugins" element={<MarketplacePluginsPage />} />
              <Route path="agents" element={<MarketplaceAgentsPage />} />
              <Route
                path="plugins/:id"
                element={<MarketplacePluginDetailPage />}
              />
              <Route
                path="agents/:id"
                element={<MarketplaceAgentDetailPage />}
              />
            </Route>

            {/* Settings */}
            <Route path="/settings" element={<EnvVarsPage />} />
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
```

- [ ] **Step 2: 全量编译验证**

```bash
cd /home/xuhao/fireman/web && npx tsc --noEmit
```

预期：无类型错误。

- [ ] **Step 3: 开发服务器验证**

```bash
cd /home/xuhao/fireman/web && npm run dev
```

预期：http://localhost:3000 可以正常访问，所有路由可导航（数据调用会失败，因为后端可能未运行，这是预期行为）。

- [ ] **Step 4: 最终提交**

```bash
cd /home/xuhao/fireman
git add web/
git commit -m "feat(web): finalize routing and complete Plan 7 frontend foundation"
```

---

## 后端 CORS 支持（可选但推荐）

如果开发环境不通过 Vite 代理，需要在 Go 后端添加 CORS 中间件。Vite 代理已配置在 `vite.config.ts` 中（`/api` → `localhost:8080`），所以开发阶段不需要 CORS。生产部署时前端会被打包为静态资源由 Go 服务器提供服务，也不需要 CORS。

---

## 设计说明

1. **状态管理分离**：Zustand 仅管理 auth token（客户端状态）；所有服务端数据通过 TanStack Query 管理（自动缓存、失效、重新获取）
2. **API 客户端**：`api-client.ts` 自动从 localStorage 读取 JWT token 注入到 Authorization header；统一错误处理通过 `ApiClientError` 类
3. **分页策略**：CRUD 列表使用 cursor-based 分页（"Load More"），市场页使用 offset-based 分页（Previous/Next + Total count）
4. **路由守卫**：`AuthGuard` 检查 Zustand store 中是否有 token，无 token 重定向到 /login
5. **组件复用**：插件和 Agent 的 form 页面通过 URL 参数区分创建/编辑模式
