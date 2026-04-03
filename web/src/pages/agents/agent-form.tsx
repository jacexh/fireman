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
    if (existing) { setName(existing.name); setDescription(existing.description); setIcon(existing.icon); }
  }, [existing]);

  const mutation = isEdit ? updateAgent : createAgent;
  const error = mutation.error;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (isEdit) {
      updateAgent.mutate({ name, description, icon }, { onSuccess: () => navigate(`/agents/${id}`) });
    } else {
      createAgent.mutate({ name, description, icon }, { onSuccess: (agent) => navigate(`/agents/${agent.id}`) });
    }
  };

  return (
    <div className="p-6 max-w-2xl">
      <Card>
        <CardHeader><CardTitle>{isEdit ? "Edit Agent" : "New Agent"}</CardTitle></CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input id="name" value={name} onChange={(e) => setName(e.target.value)} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="icon">Icon (emoji or URL)</Label>
              <Input id="icon" value={icon} onChange={(e) => setIcon(e.target.value)} placeholder="e.g. 🤖" />
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">Description</Label>
              <Textarea id="description" value={description} onChange={(e) => setDescription(e.target.value)} rows={3} />
            </div>
            {error && (
              <p className="text-sm text-destructive">
                {error instanceof ApiClientError ? error.apiError.message : "Operation failed"}
              </p>
            )}
            <div className="flex gap-2">
              <Button type="submit" disabled={mutation.isPending}>{mutation.isPending ? "Saving..." : "Save"}</Button>
              <Button type="button" variant="outline" onClick={() => navigate(-1)}>Cancel</Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
