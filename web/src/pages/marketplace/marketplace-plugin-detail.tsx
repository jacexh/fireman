import { useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Download, Trash2 } from "lucide-react";
import { useState } from "react";
import { useMarketplacePlugin, useInstallPlugin, useUninstallPlugin } from "@/hooks/use-marketplace";
import { PLUGIN_TYPE_LABELS } from "@/lib/constants";
import { formatTimestamp } from "@/lib/utils";

export default function MarketplacePluginDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: plugin, isLoading } = useMarketplacePlugin(id!);
  const installPlugin = useInstallPlugin();
  const uninstallPlugin = useUninstallPlugin();
  const [selectedVersionId, setSelectedVersionId] = useState<string>("");

  if (isLoading || !plugin) return <div className="p-6 text-muted-foreground">Loading...</div>;

  const latestVersionId = selectedVersionId ||
    (plugin.versions.length > 0 ? plugin.versions[plugin.versions.length - 1].id : "");

  const handleInstall = () => {
    installPlugin.mutate({ id: id!, data: { versionId: latestVersionId } });
  };

  return (
    <div className="p-6 space-y-6 max-w-3xl">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">{plugin.name}</h1>
          <p className="text-muted-foreground mt-1">{plugin.description}</p>
          <div className="flex gap-2 mt-2">
            <Badge variant="secondary">{PLUGIN_TYPE_LABELS[plugin.type]}</Badge>
            <span className="flex items-center gap-1 text-sm text-muted-foreground">
              <Download className="h-4 w-4" />{plugin.installCount} installs
            </span>
          </div>
        </div>
        <div className="flex gap-2 items-center">
          {plugin.installed ? (
            <Button variant="destructive" size="sm" onClick={() => uninstallPlugin.mutate(id!)}
              disabled={uninstallPlugin.isPending}>
              <Trash2 className="mr-2 h-4 w-4" />{uninstallPlugin.isPending ? "Uninstalling..." : "Uninstall"}
            </Button>
          ) : (
            <>
              <Select value={latestVersionId} onValueChange={(v) => v != null && setSelectedVersionId(v)}>
                <SelectTrigger className="w-28"><SelectValue /></SelectTrigger>
                <SelectContent>
                  {plugin.versions.map((v) => (
                    <SelectItem key={v.id} value={v.id}>v{v.versionNumber}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Button size="sm" onClick={handleInstall} disabled={installPlugin.isPending || !latestVersionId}>
                <Download className="mr-2 h-4 w-4" />{installPlugin.isPending ? "Installing..." : "Install"}
              </Button>
            </>
          )}
        </div>
      </div>

      <Card>
        <CardHeader><CardTitle>Versions</CardTitle></CardHeader>
        <CardContent>
          <div className="space-y-2">
            {plugin.versions.map((v) => (
              <div key={v.id} className="flex items-center justify-between py-2 border-b last:border-0">
                <span className="font-medium">v{v.versionNumber}</span>
                <span className="text-sm text-muted-foreground">{formatTimestamp(v.createdAt)}</span>
                {plugin.installedVersionId === v.id && <Badge variant="secondary">Current</Badge>}
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
