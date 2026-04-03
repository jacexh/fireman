import { useRef, useEffect } from "react";
import type { ChatItem } from "@/types/ws";
import {
  Terminal,
  FilePlus,
  FileMinus,
  FileEdit,
  Info,
} from "lucide-react";

interface Props {
  items: ChatItem[];
}

function statusIcon(content: string) {
  if (content.startsWith("File ")) {
    if (content.includes("created")) return <FilePlus className="h-3.5 w-3.5 text-green-600" />;
    if (content.includes("delete")) return <FileMinus className="h-3.5 w-3.5 text-red-600" />;
    if (content.includes("modif")) return <FileEdit className="h-3.5 w-3.5 text-blue-600" />;
  }
  return <Info className="h-3.5 w-3.5 text-muted-foreground" />;
}

export function WorkspacePanel({ items }: Props) {
  const bottomRef = useRef<HTMLDivElement>(null);

  const activityItems = items.filter(
    (it): it is Extract<ChatItem, { kind: "tool_use" | "tool_result" | "status" }> =>
      it.kind === "tool_use" || it.kind === "tool_result" || it.kind === "status"
  );

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [activityItems.length]);

  if (activityItems.length === 0) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        <p className="text-sm">Activity will appear here as the agent works...</p>
      </div>
    );
  }

  return (
    <div className="h-full overflow-auto">
      <div className="border-b px-4 py-2">
        <h3 className="text-sm font-medium">Activity</h3>
      </div>
      <div className="space-y-1 p-2">
        {activityItems.map((item) => (
          <div
            key={item.id}
            className="flex items-start gap-2 rounded px-2 py-1.5 text-xs hover:bg-muted/50"
          >
            {item.kind === "status" ? (
              statusIcon(item.content)
            ) : (
              <Terminal className="mt-0.5 h-3.5 w-3.5 text-muted-foreground" />
            )}
            <div className="min-w-0 flex-1">
              {item.kind === "tool_use" && (
                <span>
                  <span className="font-mono font-medium">{item.tool}</span>
                  <span className="text-muted-foreground"> — {item.toolStatus}</span>
                </span>
              )}
              {item.kind === "tool_result" && (
                <span>
                  <span className="font-mono font-medium">{item.tool}</span>
                  <span className="text-muted-foreground"> → {item.toolStatus}</span>
                  {item.output && (
                    <pre className="mt-1 max-h-20 overflow-auto rounded bg-muted p-1 font-mono">
                      {item.output.slice(0, 200)}
                      {item.output.length > 200 ? "..." : ""}
                    </pre>
                  )}
                </span>
              )}
              {item.kind === "status" && (
                <span className="text-muted-foreground">{item.content}</span>
              )}
            </div>
          </div>
        ))}
        <div ref={bottomRef} />
      </div>
    </div>
  );
}
