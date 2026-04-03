import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Search, Download, Check } from "lucide-react";
import { useMarketplaceAgents } from "@/hooks/use-marketplace";

export default function MarketplaceAgentsPage() {
  const [search, setSearch] = useState("");
  const [offset, setOffset] = useState(0);
  const limit = 20;

  const { data, isLoading } = useMarketplaceAgents({ search: search || undefined, offset, limit });

  return (
    <div className="space-y-4">
      <div className="relative">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
        <Input placeholder="Search agents..." value={search}
          onChange={(e) => { setSearch(e.target.value); setOffset(0); }} className="pl-10" />
      </div>

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {data?.data.map((agent) => (
            <Link key={agent.id} to={`/marketplace/agents/${agent.id}`}>
              <Card className="hover:border-primary transition-colors h-full">
                <CardContent className="pt-4 space-y-2">
                  <div className="flex items-start justify-between">
                    <h3 className="font-medium">
                      {agent.icon && <span className="mr-2">{agent.icon}</span>}{agent.name}
                    </h3>
                    {agent.installed && (
                      <Badge variant="secondary" className="ml-2">
                        <Check className="mr-1 h-3 w-3" /> Installed
                      </Badge>
                    )}
                  </div>
                  <p className="text-sm text-muted-foreground line-clamp-2">{agent.description}</p>
                  <span className="flex items-center gap-1 text-xs text-muted-foreground">
                    <Download className="h-3 w-3" />{agent.installCount}
                  </span>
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
