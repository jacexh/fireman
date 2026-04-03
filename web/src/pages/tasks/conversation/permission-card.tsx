// web/src/pages/tasks/conversation/permission-card.tsx
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { ShieldAlert, Check, X } from "lucide-react";
import type { ChatItem } from "@/types/ws";

interface Props {
  item: Extract<ChatItem, { kind: "permission_request" }>;
  onRespond: (requestId: string, allowed: boolean) => void;
}

export function PermissionCard({ item, onRespond }: Props) {
  return (
    <Card className="my-2 border-yellow-300 bg-yellow-50 dark:border-yellow-700 dark:bg-yellow-950">
      <CardContent className="flex items-start gap-3 p-4">
        <ShieldAlert className="mt-0.5 h-5 w-5 shrink-0 text-yellow-600" />
        <div className="flex-1 space-y-2">
          <p className="text-sm font-medium">
            Permission required: <span className="font-mono">{item.tool}</span>
          </p>
          <pre className="max-h-32 overflow-auto rounded bg-white/60 p-2 font-mono text-xs dark:bg-black/20">
            {item.command}
          </pre>
          {item.resolved === null ? (
            <div className="flex gap-2">
              <Button
                type="button"
                size="sm"
                onClick={() => onRespond(item.requestId, true)}
              >
                <Check className="mr-1 h-3 w-3" /> Allow
              </Button>
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => onRespond(item.requestId, false)}
              >
                <X className="mr-1 h-3 w-3" /> Deny
              </Button>
            </div>
          ) : (
            <p className="text-xs text-muted-foreground">
              {item.resolved ? "Allowed" : "Denied"}
            </p>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
