import { useState } from "react";
import { useParams, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Pencil, Eye, EyeOff } from "lucide-react";
import { useAgent, useAgentVersions, useCreateAgentVersion, useUpdateAgentVisibility } from "@/hooks/use-agents";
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

  if (isLoading || !agent) return <div className="p-6 text-muted-foreground">Loading...</div>;

  const handleCreateVersion = () => {
    const pluginVersionIds = pluginVersionIdsStr.split(",").map((s) => s.trim()).filter(Boolean);
    createVersion.mutate({ systemPrompt, pluginVersionIds }, {
      onSuccess: () => { setSystemPrompt(""); setPluginVersionIdsStr(""); setShowVersionForm(false); },
    });
  };

  const toggleVisibility = () => {
    const next = agent.visibility === Visibility.Private ? Visibility.Public : Visibility.Private;
    updateVisibility.mutate({ visibility: next });
  };

  return (
    <div className="p-6 space-y-6 max-w-4xl">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">
            {agent.icon && <span className="mr-2">{agent.icon}</span>}{agent.name}
          </h1>
          <p className="text-muted-foreground mt-1">{agent.description}</p>
          <Badge variant="outline" className="mt-2">{VISIBILITY_LABELS[agent.visibility]}</Badge>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={toggleVisibility}>
            {agent.visibility === Visibility.Private ? (
              <><Eye className="mr-2 h-4 w-4" /> Publish</>
            ) : (
              <><EyeOff className="mr-2 h-4 w-4" /> Make Private</>
            )}
          </Button>
          <Button variant="outline" size="sm" onClick={() => navigate(`/agents/${id}/edit`)}>
            <Pencil className="mr-2 h-4 w-4" /> Edit
          </Button>
        </div>
      </div>

      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>Versions</CardTitle>
          <Button size="sm" onClick={() => setShowVersionForm(!showVersionForm)}>New Version</Button>
        </CardHeader>
        <CardContent className="space-y-4">
          {showVersionForm && (
            <div className="space-y-3 border rounded-md p-4">
              <div className="space-y-2">
                <Label>System Prompt</Label>
                <Textarea placeholder="Enter system prompt..." value={systemPrompt}
                  onChange={(e) => setSystemPrompt(e.target.value)} rows={6} className="font-mono text-sm" />
              </div>
              <div className="space-y-2">
                <Label>Plugin Version IDs (comma-separated)</Label>
                <Input placeholder="e.g. id1, id2, id3" value={pluginVersionIdsStr}
                  onChange={(e) => setPluginVersionIdsStr(e.target.value)} />
              </div>
              <div className="flex gap-2">
                <Button size="sm" onClick={handleCreateVersion}
                  disabled={createVersion.isPending || !systemPrompt.trim()}>
                  {createVersion.isPending ? "Creating..." : "Create"}
                </Button>
                <Button size="sm" variant="outline" onClick={() => setShowVersionForm(false)}>Cancel</Button>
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
                  <TableCell className="font-medium">v{v.versionNumber}</TableCell>
                  <TableCell><Badge variant="secondary">{v.pluginVersionIds.length} plugins</Badge></TableCell>
                  <TableCell className="text-muted-foreground">{formatTimestamp(v.createdAt)}</TableCell>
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
