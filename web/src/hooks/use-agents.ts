import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type {
  Agent, AgentVersion, CreateAgentRequest, UpdateAgentRequest,
  CreateAgentVersionRequest, UpdateVisibilityRequest, CursorParams,
} from "@/types/api";

export function useAgents(params?: CursorParams) {
  return useQuery({
    queryKey: ["agents", params],
    queryFn: async () => {
      const res = await api.get<Agent[]>("/api/v1/agents", params);
      return { data: res.data ?? [], pagination: res.pagination };
    },
  });
}

export function useAgent(id: string) {
  return useQuery({
    queryKey: ["agents", id],
    queryFn: async () => {
      const res = await api.get<Agent>(`/api/v1/agents/${id}`);
      return res.data!;
    },
    enabled: !!id,
  });
}

export function useAgentVersions(agentId: string) {
  return useQuery({
    queryKey: ["agents", agentId, "versions"],
    queryFn: async () => {
      const res = await api.get<AgentVersion[]>(`/api/v1/agents/${agentId}/versions`);
      return res.data ?? [];
    },
    enabled: !!agentId,
  });
}

export function useCreateAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreateAgentRequest) => {
      const res = await api.post<Agent>("/api/v1/agents", data);
      return res.data!;
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}

export function useUpdateAgent(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateAgentRequest) => api.put(`/api/v1/agents/${id}`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}

export function useDeleteAgent() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/agents/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}

export function useCreateAgentVersion(agentId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (data: CreateAgentVersionRequest) => {
      const res = await api.post<AgentVersion>(`/api/v1/agents/${agentId}/versions`, data);
      return res.data!;
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents", agentId, "versions"] }),
  });
}

export function useUpdateAgentVisibility(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateVisibilityRequest) => api.put(`/api/v1/agents/${id}/visibility`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["agents"] }),
  });
}
