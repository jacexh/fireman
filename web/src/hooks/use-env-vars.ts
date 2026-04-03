import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type { EnvVar, CreateEnvVarRequest, UpdateEnvVarRequest } from "@/types/api";

export function useEnvVars() {
  return useQuery({
    queryKey: ["env-vars"],
    queryFn: async () => {
      const res = await api.get<EnvVar[]>("/api/v1/env-vars");
      return res.data ?? [];
    },
  });
}

export function useCreateEnvVar() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateEnvVarRequest) => api.post<EnvVar>("/api/v1/env-vars", data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["env-vars"] }),
  });
}

export function useUpdateEnvVar(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateEnvVarRequest) => api.put(`/api/v1/env-vars/${id}`, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["env-vars"] }),
  });
}

export function useDeleteEnvVar() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/env-vars/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["env-vars"] }),
  });
}
