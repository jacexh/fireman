// web/src/pages/tasks/conversation/chat-message.tsx
import type { ChatItem } from "@/types/ws";
import { cn } from "@/lib/utils";
import { User, Bot } from "lucide-react";

interface Props {
  item: Extract<ChatItem, { kind: "user" | "assistant" }>;
}

export function ChatMessage({ item }: Props) {
  const isUser = item.kind === "user";

  return (
    <div className={cn("flex gap-3 py-3", isUser && "flex-row-reverse")}>
      <div
        className={cn(
          "flex h-8 w-8 shrink-0 items-center justify-center rounded-full",
          isUser ? "bg-primary text-primary-foreground" : "bg-muted"
        )}
      >
        {isUser ? <User className="h-4 w-4" /> : <Bot className="h-4 w-4" />}
      </div>
      <div
        className={cn(
          "max-w-[80%] rounded-lg px-4 py-2 text-sm whitespace-pre-wrap",
          isUser
            ? "bg-primary text-primary-foreground"
            : "bg-muted text-foreground"
        )}
      >
        {item.content}
      </div>
    </div>
  );
}
