import { useState, useRef, useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Send, Loader2, StopCircle, Bot } from "lucide-react";
import type { ChatItem, ConnectionStatus } from "@/types/ws";
import { ChatMessage } from "./chat-message";
import { ToolCallBlock } from "./tool-call-block";
import { PermissionCard } from "./permission-card";

interface Props {
  items: ChatItem[];
  streamingText: string;
  status: ConnectionStatus;
  onSend: (content: string) => void;
  onRespondPermission: (requestId: string, allowed: boolean) => void;
  onInterrupt: () => void;
}

export function ChatPanel({
  items,
  streamingText,
  status,
  onSend,
  onRespondPermission,
  onInterrupt,
}: Props) {
  const [input, setInput] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [items, streamingText]);

  const handleSubmit = () => {
    const trimmed = input.trim();
    if (!trimmed) return;
    onSend(trimmed);
    setInput("");
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSubmit();
    }
  };

  const isStreaming = streamingText.length > 0;

  return (
    <div className="flex h-full flex-col">
      {/* Messages */}
      <div className="flex-1 overflow-auto px-4 py-2">
        {items.map((item) => {
          switch (item.kind) {
            case "user":
            case "assistant":
              return <ChatMessage key={item.id} item={item} />;
            case "tool_use":
            case "tool_result":
              return <ToolCallBlock key={item.id} item={item} />;
            case "permission_request":
              return (
                <PermissionCard
                  key={item.id}
                  item={item}
                  onRespond={onRespondPermission}
                />
              );
            case "status":
              return (
                <p
                  key={item.id}
                  className="py-1 text-center text-xs text-muted-foreground"
                >
                  {item.content}
                </p>
              );
            default: {
              const _exhaustive: never = item;
              return null;
            }
          }
        })}

        {/* Streaming indicator */}
        {isStreaming && (
          <div className="flex gap-3 py-3">
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-muted">
              <Bot className="h-4 w-4" />
            </div>
            <div className="max-w-[80%] rounded-lg bg-muted px-4 py-2 text-sm whitespace-pre-wrap">
              {streamingText}
              <span className="ml-1 inline-block h-4 w-1 animate-pulse bg-foreground" />
            </div>
          </div>
        )}

        <div ref={bottomRef} />
      </div>

      {/* Input */}
      <div className="border-t p-4">
        {status !== "connected" ? (
          <div className="flex items-center justify-center gap-2 text-sm text-muted-foreground">
            <Loader2 className="h-4 w-4 animate-spin" />
            {status === "connecting" ? "Connecting..." : status === "error" ? "Connection error" : "Disconnected"}
          </div>
        ) : (
          <div className="flex gap-2">
            <Textarea
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="Type a message... (Enter to send, Shift+Enter for newline)"
              rows={1}
              className="min-h-[40px] resize-none"
            />
            {isStreaming ? (
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="shrink-0"
                onClick={onInterrupt}
                title="Interrupt"
              >
                <StopCircle className="h-4 w-4" />
              </Button>
            ) : (
              <Button
                type="button"
                size="icon"
                className="shrink-0"
                onClick={handleSubmit}
                disabled={!input.trim()}
                title="Send"
              >
                <Send className="h-4 w-4" />
              </Button>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
