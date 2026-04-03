import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from "@/components/ui/table";
import { Plus, Trash2 } from "lucide-react";
import { usePlugins, useDeletePlugin } from "@/hooks/use-plugins";
import { PLUGIN_TYPE_LABELS, VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function PluginListPage() {
  const [cursor, setCursor] = useState<string | undefined>();
  const { data, isLoading } = usePlugins({ cursor, limit: 20 });
  const deletePlugin = useDeletePlugin();
  const navigate = useNavigate();

  return (
    <div className="p-6 space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Plugins</h1>
        <Button onClick={() => navigate("/plugins/new")}>
          <Plus className="mr-2 h-4 w-4" /> New Plugin
        </Button>
      </div>
      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Type</TableHead>
                <TableHead>Visibility</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((plugin) => (
                <TableRow key={plugin.id}>
                  <TableCell>
                    <Link to={`/plugins/${plugin.id}`} className="font-medium hover:underline">
                      {plugin.name}
                    </Link>
                  </TableCell>
                  <TableCell>
                    <Badge variant="secondary">{PLUGIN_TYPE_LABELS[plugin.type]}</Badge>
                  </TableCell>
                  <TableCell>{VISIBILITY_LABELS[plugin.visibility]}</TableCell>
                  <TableCell className="text-muted-foreground">{formatTimestamp(plugin.createdAt)}</TableCell>
                  <TableCell>
                    <Button variant="ghost" size="icon" onClick={() => deletePlugin.mutate(plugin.id)}>
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          {data?.pagination?.hasMore && (
            <div className="flex justify-center">
              <Button variant="outline" onClick={() => setCursor(data.pagination?.cursor)}>Load More</Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
