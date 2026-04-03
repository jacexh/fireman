import { PluginType, Visibility, TaskStatus } from "@/types/api";

export const PLUGIN_TYPE_LABELS: Record<PluginType, string> = {
  [PluginType.Skill]: "Skill",
  [PluginType.Hook]: "Hook",
  [PluginType.Command]: "Command",
  [PluginType.Rule]: "Rule",
};

export const VISIBILITY_LABELS: Record<Visibility, string> = {
  [Visibility.Private]: "Private",
  [Visibility.Public]: "Public",
};

export const TASK_STATUS_LABELS: Record<TaskStatus, string> = {
  [TaskStatus.Pending]: "Pending",
  [TaskStatus.Running]: "Running",
  [TaskStatus.Paused]: "Paused",
  [TaskStatus.Completed]: "Completed",
  [TaskStatus.Expired]: "Expired",
};

export const TASK_STATUS_COLORS: Record<TaskStatus, string> = {
  [TaskStatus.Pending]: "bg-gray-100 text-gray-700",
  [TaskStatus.Running]: "bg-green-100 text-green-700",
  [TaskStatus.Paused]: "bg-yellow-100 text-yellow-700",
  [TaskStatus.Completed]: "bg-blue-100 text-blue-700",
  [TaskStatus.Expired]: "bg-red-100 text-red-700",
};
