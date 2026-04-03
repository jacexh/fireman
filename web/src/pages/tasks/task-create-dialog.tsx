import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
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
    const pluginVersionIds = pluginVersionIdsStr.split(",").map((s) => s.trim()).filter(Boolean);
    createTask.mutate({ name, agentVersionId, pluginVersionIds }, {
      onSuccess: (task) => {
        setOpen(false); setName(""); setAgentVersionId(""); setPluginVersionIdsStr("");
        onCreated?.(task.id);
      },
    });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button><Plus className="mr-2 h-4 w-4" /> New Task</Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader><DialogTitle>Create Task</DialogTitle></DialogHeader>
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="task-name">Task Name</Label>
            <Input id="task-name" value={name} onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Build HTTP server" />
          </div>
          <div className="space-y-2">
            <Label htmlFor="agent-version-id">Agent Version ID</Label>
            <Input id="agent-version-id" value={agentVersionId}
              onChange={(e) => setAgentVersionId(e.target.value)} placeholder="UUID of the agent version" />
          </div>
          <div className="space-y-2">
            <Label htmlFor="plugin-ids">Additional Plugin Version IDs (comma-separated, optional)</Label>
            <Input id="plugin-ids" value={pluginVersionIdsStr}
              onChange={(e) => setPluginVersionIdsStr(e.target.value)} placeholder="e.g. id1, id2" />
          </div>
          {createTask.error && (
            <p className="text-sm text-destructive">
              {createTask.error instanceof ApiClientError ? createTask.error.apiError.message : "Failed to create task"}
            </p>
          )}
          <Button onClick={handleCreate} disabled={createTask.isPending || !name.trim() || !agentVersionId.trim()}
            className="w-full">
            {createTask.isPending ? "Creating..." : "Create Task"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
