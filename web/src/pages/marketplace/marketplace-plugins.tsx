import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Card, CardContent } from "@/components/ui/card";
import { Search, Download, Check } from "lucide-react";
import { useMarketplacePlugins } from "@/hooks/use-marketplace";
import { PluginType } from "@/types/api";
import { PLUGIN_TYPE_LABELS } from "@/lib/constants";

export default function MarketplacePluginsPage() {
  const [search, setSearch] = useState("");
  const [type, setType] = useState<string>("all");
  const [offset, setOffset] = useState(0);
  const limit = 20;

  const params = {
    search: search || undefined,
    type: type !== "all" ? Number(type) as PluginType : undefined,
    offset,
    limit,
  };
  const { data, isLoading } = useMarketplacePlugins(params);

  return (
    <div className="space-y-4">
      <div className="flex gap-3">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input placeholder="Search plugins..." value={search}
            onChange={(e) => { setSearch(e.target.value); setOffset(0); }} className="pl-10" />
        </div>
        <Select value={type} onValueChange={(v) => { if (v != null) { setType(v); setOffset(0); } }}>
          <SelectTrigger className="w-36"><SelectValue placeholder="All types" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All types</SelectItem>
            {Object.entries(PLUGIN_TYPE_LABELS).map(([val, label]) => (
              <SelectItem key={val} value={val}>{label}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {data?.data.map((plugin) => (
            <Link key={plugin.id} to={`/marketplace/plugins/${plugin.id}`}>
              <Card className="hover:border-primary transition-colors h-full">
                <CardContent className="pt-4 space-y-2">
                  <div className="flex items-start justify-between">
                    <h3 className="font-medium">{plugin.name}</h3>
                    {plugin.installed && (
                      <Badge variant="secondary" className="ml-2">
                        <Check className="mr-1 h-3 w-3" /> Installed
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-muted-foreground line-clamp-2">{plugin.description}</p>
                  <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant="outline">{PLUGIN_TYPE_LABELS[plugin.type]}</Badge>
                    <span className="flex items-center gap-1"><Download className="h-3 w-3" />{plugin.installCount}</span>
                  </div>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      )}

      {data?.pagination && (
        <div className="flex items-center justify-between">
          <span className="text-sm text-muted-foreground">{data.pagination.total} total</span>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - limit))}>Previous</Button>
            <Button variant="outline" size="sm" disabled={!data.pagination.hasMore}
              onClick={() => setOffset(offset + limit)}>Next</Button>
          </div>
        </div>
      )}
    </div>
  );
}
