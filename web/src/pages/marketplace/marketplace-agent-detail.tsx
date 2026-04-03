import { useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Download, Trash2 } from "lucide-react";
import { useState } from "react";
import { useMarketplaceAgent, useInstallAgent, useUninstallAgent } from "@/hooks/use-marketplace";
import { formatTimestamp } from "@/lib/utils";

export default function MarketplaceAgentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: agent, isLoading } = useMarketplaceAgent(id!);
  const installAgent = useInstallAgent();
  const uninstallAgent = useUninstallAgent();
  const [selectedVersionId, setSelectedVersionId] = useState<string>("");

  if (isLoading || !agent) return <div className="p-6 text-muted-foreground">Loading...</div>;

  const latestVersionId = selectedVersionId ||
    (agent.versions.length > 0 ? agent.versions[agent.versions.length - 1].id : "");

  const handleInstall = () => {
    installAgent.mutate({ id: id!, data: { versionId: latestVersionId } });
  };

  return (
    <div className="p-6 space-y-6 max-w-3xl">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">
            {agent.icon && <span className="mr-2">{agent.icon}</span>}{agent.name}
          </h1>
          <p className="text-muted-foreground mt-1">{agent.description}</p>
          <span className="flex items-center gap-1 text-sm text-muted-foreground mt-2">
            <Download className="h-4 w-4" />{agent.installCount} installs
          </span>
        </div>
        <div className="flex gap-2 items-center">
          {agent.installed ? (
            <Button variant="destructive" size="sm" onClick={() => uninstallAgent.mutate(id!)}
              disabled={uninstallAgent.isPending}>
              <Trash2 className="mr-2 h-4 w-4" />{uninstallAgent.isPending ? "Uninstalling..." : "Uninstall"}
            </Button>
          ) : (
            <>
              <Select value={latestVersionId} onValueChange={(v) => v != null && setSelectedVersionId(v)}>
                <SelectTrigger className="w-28"><SelectValue /></SelectTrigger>
                <SelectContent>
                  {agent.versions.map((v) => (
                    <SelectItem key={v.id} value={v.id}>v{v.versionNumber}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Button size="sm" onClick={handleInstall} disabled={installAgent.isPending || !latestVersionId}>
                <Download className="mr-2 h-4 w-4" />{installAgent.isPending ? "Installing..." : "Install"}
              </Button>
            </>
          )}
        </div>
      </div>

      <Card>
        <CardHeader><CardTitle>Versions</CardTitle></CardHeader>
        <CardContent>
          <div className="space-y-2">
            {agent.versions.map((v) => (
              <div key={v.id} className="flex items-center justify-between py-2 border-b last:border-0">
                <span className="font-medium">v{v.versionNumber}</span>
                <span className="text-sm text-muted-foreground">{formatTimestamp(v.createdAt)}</span>
                {agent.installedVersionId === v.id && <Badge variant="secondary">Current</Badge>}
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
