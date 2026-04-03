import { useState } from "react";
import { useParams, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table";
import { Pencil, Eye, EyeOff } from "lucide-react";
import {
  usePlugin, usePluginVersions, useCreatePluginVersion, useUpdatePluginVisibility,
} from "@/hooks/use-plugins";
import { Visibility } from "@/types/api";
import { PLUGIN_TYPE_LABELS, VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function PluginDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: plugin, isLoading } = usePlugin(id!);
  const { data: versions } = usePluginVersions(id!);
  const createVersion = useCreatePluginVersion(id!);
  const updateVisibility = useUpdatePluginVisibility(id!);

  const [newContent, setNewContent] = useState("");
  const [showVersionForm, setShowVersionForm] = useState(false);

  if (isLoading || !plugin) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  const handleCreateVersion = () => {
    createVersion.mutate({ content: newContent }, {
      onSuccess: () => { setNewContent(""); setShowVersionForm(false); },
    });
  };

  const toggleVisibility = () => {
    const next = plugin.visibility === Visibility.Private ? Visibility.Public : Visibility.Private;
    updateVisibility.mutate({ visibility: next });
  };

  return (
    <div className="p-6 space-y-6 max-w-4xl">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">{plugin.name}</h1>
          <p className="text-muted-foreground mt-1">{plugin.description}</p>
          <div className="flex gap-2 mt-2">
            <Badge variant="secondary">{PLUGIN_TYPE_LABELS[plugin.type]}</Badge>
            <Badge variant="outline">{VISIBILITY_LABELS[plugin.visibility]}</Badge>
          </div>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={toggleVisibility}>
            {plugin.visibility === Visibility.Private ? (
              <><Eye className="mr-2 h-4 w-4" /> Publish</>
            ) : (
              <><EyeOff className="mr-2 h-4 w-4" /> Make Private</>
            )}
          </Button>
          <Button variant="outline" size="sm" onClick={() => navigate(`/plugins/${id}/edit`)}>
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
            <div className="space-y-2 border rounded-md p-4">
              <Textarea placeholder="Enter plugin content..." value={newContent}
                onChange={(e) => setNewContent(e.target.value)} rows={8} className="font-mono text-sm" />
              <div className="flex gap-2">
                <Button size="sm" onClick={handleCreateVersion}
                  disabled={createVersion.isPending || !newContent.trim()}>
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
                <TableHead>Created</TableHead>
                <TableHead>Content Preview</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {versions?.map((v) => (
                <TableRow key={v.id}>
                  <TableCell className="font-medium">v{v.versionNumber}</TableCell>
                  <TableCell className="text-muted-foreground">{formatTimestamp(v.createdAt)}</TableCell>
                  <TableCell className="max-w-md truncate text-muted-foreground font-mono text-xs">
                    {v.content.slice(0, 120)}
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
