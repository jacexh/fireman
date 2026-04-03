import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  Plugin,
  PluginVersion,
  CreatePluginRequest,
  UpdatePluginRequest,
  CreatePluginVersionRequest,
  UpdateVisibilityRequest,
  CursorParams,
} from "@/types/api";

export function usePlugins(params?: CursorParams) {
  return useQuery({
    queryKey: ["plugins", params],
    queryFn: async () => {
      const res = await api.get<Plugin[]>("/api/v1/plugins", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function usePlugin(id: string) {
  return useQuery({
    queryKey: ["plugins", id],
    queryFn: async () => {
      const res = await api.get<Plugin>(`/api/v1/plugins/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function usePluginVersions(pluginId: string) {
  return useQuery({
    queryKey: ["plugins", pluginId, "versions"],
    queryFn: async () => {
      const res = await api.get<PluginVersion[]>(
        `/api/v1/plugins/${pluginId}/versions`
      );
      return res.data ?? [];
    },
    enabled: !!pluginId,
  });
}

export function useCreatePlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreatePluginRequest) => {
      const res = await api.post<Plugin>("/api/v1/plugins", data);
      return res.data!;
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}

export function useUpdatePlugin(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdatePluginRequest) =>
      api.put(`/api/v1/plugins/${id}`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}

export function useDeletePlugin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/plugins/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}

export function useCreatePluginVersion(pluginId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreatePluginVersionRequest) =>
      api.post<PluginVersion>(`/api/v1/plugins/${pluginId}/versions`, data),
    onSuccess: () =>
      qc.invalidateQueries({ queryKey: ["plugins", pluginId, "versions"] }),
  });
}

export function useUpdatePluginVisibility(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateVisibilityRequest) =>
      api.put(`/api/v1/plugins/${id}/visibility`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["plugins"] }),
  });
}
