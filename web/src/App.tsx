import { BrowserRouter, Routes, Route, Navigate } from "react-router";
import { AuthGuard } from "@/components/auth-guard";
import { AppLayout } from "@/components/app-layout";

import LoginPage from "@/pages/login";
import RegisterPage from "@/pages/register";

import PluginListPage from "@/pages/plugins/plugin-list";
import PluginFormPage from "@/pages/plugins/plugin-form";
import PluginDetailPage from "@/pages/plugins/plugin-detail";

import AgentListPage from "@/pages/agents/agent-list";
import AgentFormPage from "@/pages/agents/agent-form";
import AgentDetailPage from "@/pages/agents/agent-detail";

import TaskListPage from "@/pages/tasks/task-list";
import TaskConversationPage from "@/pages/tasks/conversation/task-conversation-page";

import MarketplaceLayout from "@/pages/marketplace/marketplace-layout";
import MarketplacePluginsPage from "@/pages/marketplace/marketplace-plugins";
import MarketplaceAgentsPage from "@/pages/marketplace/marketplace-agents";
import MarketplacePluginDetailPage from "@/pages/marketplace/marketplace-plugin-detail";
import MarketplaceAgentDetailPage from "@/pages/marketplace/marketplace-agent-detail";

import EnvVarsPage from "@/pages/settings/env-vars";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route element={<AuthGuard />}>
          <Route element={<AppLayout />}>
            <Route index element={<Navigate to="/tasks" replace />} />
            <Route path="/tasks" element={<TaskListPage />} />
            <Route path="/tasks/:id" element={<TaskConversationPage />} />
            <Route path="/plugins" element={<PluginListPage />} />
            <Route path="/plugins/new" element={<PluginFormPage />} />
            <Route path="/plugins/:id" element={<PluginDetailPage />} />
            <Route path="/plugins/:id/edit" element={<PluginFormPage />} />
            <Route path="/agents" element={<AgentListPage />} />
            <Route path="/agents/new" element={<AgentFormPage />} />
            <Route path="/agents/:id" element={<AgentDetailPage />} />
            <Route path="/agents/:id/edit" element={<AgentFormPage />} />
            <Route path="/marketplace" element={<MarketplaceLayout />}>
              <Route index element={<Navigate to="/marketplace/plugins" replace />} />
              <Route path="plugins" element={<MarketplacePluginsPage />} />
              <Route path="agents" element={<MarketplaceAgentsPage />} />
              <Route path="plugins/:id" element={<MarketplacePluginDetailPage />} />
              <Route path="agents/:id" element={<MarketplaceAgentDetailPage />} />
            </Route>
            <Route path="/settings" element={<EnvVarsPage />} />
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
