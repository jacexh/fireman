// web/src/types/ws.ts

// ─── Outgoing (client → server) ───

export interface WsUserMessage {
  type: "message";
  content: string;
}

export interface WsPermissionResponse {
  type: "permission_response";
  requestId: string;
  allowed: boolean;
}

export interface WsInterrupt {
  type: "interrupt";
}

export type WsOutgoing = WsUserMessage | WsPermissionResponse | WsInterrupt;

// ─── Incoming (server → client) ───

export interface WsAssistantText {
  type: "assistant_text";
  content: string;
  streaming: boolean;
}

export interface WsToolUse {
  type: "tool_use";
  tool: string;
  input: string;
  status: string;
}

export interface WsToolResult {
  type: "tool_result";
  tool: string;
  output: string;
  status: string;
}

export interface WsPermissionRequest {
  type: "permission_request";
  requestId: string;
  tool: string;
  command: string;
}

export interface WsFileChanged {
  type: "file_changed";
  path: string;
  action: string;
}

export interface WsTaskStatus {
  type: "task_status";
  status: string;
  message?: string;
}

export type WsIncoming =
  | WsAssistantText
  | WsToolUse
  | WsToolResult
  | WsPermissionRequest
  | WsFileChanged
  | WsTaskStatus;

// ─── UI display items ───

export type ChatItem =
  | { id: string; kind: "user"; content: string; timestamp: number }
  | { id: string; kind: "assistant"; content: string; timestamp: number }
  | { id: string; kind: "tool_use"; tool: string; input: string; toolStatus: string; timestamp: number; content: string }
  | { id: string; kind: "tool_result"; tool: string; output: string; toolStatus: string; timestamp: number; content: string }
  | { id: string; kind: "permission_request"; requestId: string; tool: string; command: string; resolved: boolean | null; timestamp: number; content: string }
  | { id: string; kind: "status"; content: string; timestamp: number };

export type ConnectionStatus = "disconnected" | "connecting" | "connected" | "error";
