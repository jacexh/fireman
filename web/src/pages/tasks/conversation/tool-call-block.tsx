// web/src/pages/tasks/conversation/tool-call-block.tsx
import { useState } from "react";
import type { ChatItem } from "@/types/ws";
import { ChevronDown, ChevronRight, Terminal } from "lucide-react";

interface Props {
  item: Extract<ChatItem, { kind: "tool_use" | "tool_result" }>;
}

export function ToolCallBlock({ item }: Props) {
  const [expanded, setExpanded] = useState(false);
  const isResult = item.kind === "tool_result";
  const label = isResult
    ? `${item.tool} → ${item.toolStatus}`
    : `${item.tool} (${item.toolStatus})`;
  const body = isResult ? item.output : item.input;

  return (
    <div className="my-1 rounded-md border text-sm">
      <button
        type="button"
        aria-expanded={expanded}
        className="flex w-full items-center gap-2 px-3 py-2 text-left text-muted-foreground hover:bg-muted/50"
        onClick={() => setExpanded(!expanded)}
      >
        {expanded ? (
          <ChevronDown className="h-3 w-3" />
        ) : (
          <ChevronRight className="h-3 w-3" />
        )}
        <Terminal className="h-3 w-3" />
        <span className="truncate">{label}</span>
      </button>
      {expanded && (
        <pre className="max-h-60 overflow-auto border-t bg-muted/30 px-3 py-2 font-mono text-xs">
          {body}
        </pre>
      )}
    </div>
  );
}
