import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Plus, Trash2 } from "lucide-react";
import { useAgents, useDeleteAgent } from "@/hooks/use-agents";
import { VISIBILITY_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function AgentListPage() {
  const [cursor, setCursor] = useState<string | undefined>();
  const { data, isLoading } = useAgents({ cursor, limit: 20 });
  const deleteAgent = useDeleteAgent();
  const navigate = useNavigate();

  return (
    <div className="p-6 space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Agents</h1>
        <Button onClick={() => navigate("/agents/new")}>
          <Plus className="mr-2 h-4 w-4" /> New Agent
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
                <TableHead>Description</TableHead>
                <TableHead>Visibility</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((agent) => (
                <TableRow key={agent.id}>
                  <TableCell>
                    <Link to={`/agents/${agent.id}`} className="font-medium hover:underline">
                      {agent.icon && <span className="mr-2">{agent.icon}</span>}
                      {agent.name}
                    </Link>
                  </TableCell>
                  <TableCell className="max-w-xs truncate text-muted-foreground">{agent.description}</TableCell>
                  <TableCell>{VISIBILITY_LABELS[agent.visibility]}</TableCell>
                  <TableCell className="text-muted-foreground">{formatTimestamp(agent.createdAt)}</TableCell>
                  <TableCell>
                    <Button variant="ghost" size="icon" onClick={() => deleteAgent.mutate(agent.id)}>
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
