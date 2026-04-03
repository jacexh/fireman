import { useEffect, useMemo } from "react";
import { useParams, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { ArrowLeft } from "lucide-react";
import { useTask } from "@/hooks/use-tasks";
import { useTaskMessages } from "@/hooks/use-task-messages";
import { useTaskWebSocket } from "@/hooks/use-task-websocket";
import { TaskStatus, MessageRole } from "@/types/api";
import type { ChatItem } from "@/types/ws";
import { TASK_STATUS_LABELS, TASK_STATUS_COLORS } from "@/lib/constants";
import { cn } from "@/lib/utils";
import { ChatPanel } from "./chat-panel";
import { WorkspacePanel } from "./workspace-panel";

export default function TaskConversationPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const taskId = id ?? "";

  const { data: task, isLoading: taskLoading } = useTask(taskId);
  const { data: history } = useTaskMessages(taskId);
  const ws = useTaskWebSocket(taskId);

  // Manage WebSocket connection based on task status
  useEffect(() => {
    if (task?.status === TaskStatus.Running && ws.status === "disconnected") {
      ws.connect();
    } else if (task?.status !== TaskStatus.Running && ws.status === "connected") {
      ws.disconnect();
    }
  }, [task?.status, ws.status, ws.connect, ws.disconnect]);

  // Convert persisted messages to ChatItem[]
  const historyItems: ChatItem[] = useMemo(() => {
    if (!history) return [];
    return history.map((msg) => ({
      id: `hist-${msg.id}`,
      kind: msg.role === MessageRole.User ? "user" as const : "assistant" as const,
      content: msg.content,
      timestamp: msg.createdAt,
    }));
  }, [history]);

  // Merge: history first, then real-time items
  const allItems = useMemo(
    () => [...historyItems, ...ws.items],
    [historyItems, ws.items]
  );

  if (taskLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <p className="text-muted-foreground">Loading task...</p>
      </div>
    );
  }

  if (!task) {
    return (
      <div className="flex h-full items-center justify-center">
        <p className="text-muted-foreground">Task not found</p>
      </div>
    );
  }

  const isRunning = task.status === TaskStatus.Running;

  return (
    <div className="flex h-full flex-col">
      {/* Header */}
      <header className="flex items-center gap-3 border-b px-4 py-2">
        <Button
          type="button"
          variant="ghost"
          size="icon"
          onClick={() => navigate("/tasks")}
        >
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <h1 className="text-lg font-semibold truncate">{task.name}</h1>
        <Badge className={cn("text-xs", TASK_STATUS_COLORS[task.status])}>
          {TASK_STATUS_LABELS[task.status]}
        </Badge>
        <div className="ml-auto flex items-center gap-2">
          {ws.status === "connected" && (
            <span className="flex items-center gap-1 text-xs text-green-600">
              <span className="h-1.5 w-1.5 rounded-full bg-green-500" />
              Connected
            </span>
          )}
        </div>
      </header>

      {/* Dual pane */}
      <div className="flex flex-1 overflow-hidden">
        {/* Left: Chat (~40%) */}
        <div className="flex w-[40%] min-w-[320px] flex-col border-r">
          <ChatPanel
            items={allItems}
            streamingText={ws.streamingText}
            status={isRunning ? ws.status : "disconnected"}
            onSend={ws.sendMessage}
            onRespondPermission={ws.respondPermission}
            onInterrupt={ws.interrupt}
          />
        </div>

        {/* Right: Workspace (~60%) */}
        <div className="flex-1">
          <WorkspacePanel items={ws.items} />
        </div>
      </div>
    </div>
  );
}
