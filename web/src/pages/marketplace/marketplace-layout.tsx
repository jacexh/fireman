import { Outlet, useLocation, useNavigate } from "react-router";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";

export default function MarketplaceLayout() {
  const location = useLocation();
  const navigate = useNavigate();
  const isAgents = location.pathname.includes("/marketplace/agents");
  const isDetail = location.pathname.match(/\/marketplace\/(plugins|agents)\/[^/]+$/);

  if (isDetail) return <Outlet />;

  return (
    <div className="p-6 space-y-4">
      <h1 className="text-2xl font-semibold">Marketplace</h1>
      <Tabs value={isAgents ? "agents" : "plugins"} onValueChange={(v) => navigate(`/marketplace/${v}`)}>
        <TabsList>
          <TabsTrigger value="plugins">Plugins</TabsTrigger>
          <TabsTrigger value="agents">Agents</TabsTrigger>
        </TabsList>
      </Tabs>
      <Outlet />
    </div>
  );
}
