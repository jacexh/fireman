import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  MarketplacePlugin, MarketplacePluginDetail, MarketplaceAgent, MarketplaceAgentDetail,
  MarketplacePluginParams, OffsetParams, InstallRequest,
} from "@/types/api";

export function useMarketplacePlugins(params?: MarketplacePluginParams) {
  return useQuery({
    queryKey: ["marketplace", "plugins", params],
    queryFn: async () => {
      const res = await api.get<MarketplacePlugin[]>("/api/v1/marketplace/plugins", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useMarketplacePlugin(id: string) {
  return useQuery({
    queryKey: ["marketplace", "plugins", id],
    queryFn: async () => {
      const res = await api.get<MarketplacePluginDetail>(`/api/v1/marketplace/plugins/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useMarketplaceAgents(params?: OffsetParams) {
  return useQuery({
    queryKey: ["marketplace", "agents", params],
    queryFn: async () => {
      const res = await api.get<MarketplaceAgent[]>("/api/v1/marketplace/agents", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useMarketplaceAgent(id: string) {
  return useQuery({
    queryKey: ["marketplace", "agents", id],
    queryFn: async () => {
      const res = await api.get<MarketplaceAgentDetail>(`/api/v1/marketplace/agents/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useInstallPlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: InstallRequest }) =>
      api.post(`/api/v1/marketplace/plugins/${id}/install`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["marketplace", "plugins"] }),
  });
}

export function useUninstallPlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/marketplace/plugins/${id}/install`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["marketplace", "plugins"] }),
  });
}

export function useInstallAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: InstallRequest }) =>
      api.post(`/api/v1/marketplace/agents/${id}/install`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["marketplace", "agents"] }),
  });
}

export function useUninstallAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/marketplace/agents/${id}/install`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["marketplace", "agents"] }),
  });
}
