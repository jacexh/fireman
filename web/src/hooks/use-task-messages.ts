// web/src/hooks/use-task-messages.ts
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api-client";
import type { Message } from "@/types/api";

export function useTaskMessages(taskId: string) {
  return useQuery({
    queryKey: ["tasks", taskId, "messages"],
    queryFn: async () => {
      const res = await api.get<Message[]>(`/api/v1/tasks/${taskId}/messages`);
      return res.data ?? [];
    },
    enabled: !!taskId,
    staleTime: Infinity,
  });
}
