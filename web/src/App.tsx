import { BrowserRouter, Routes, Route, Navigate } from "react-router";
import { AuthGuard } from "@/components/auth-guard";
import { AppLayout } from "@/components/app-layout";
import LoginPage from "@/pages/login";
import RegisterPage from "@/pages/register";
import PluginListPage from "@/pages/plugins/plugin-list";
import PluginFormPage from "@/pages/plugins/plugin-form";
import PluginDetailPage from "@/pages/plugins/plugin-detail";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route element={<AuthGuard />}>
          <Route element={<AppLayout />}>
            <Route index element={<Navigate to="/tasks" replace />} />
            <Route path="/tasks" element={<div className="p-6">Tasks</div>} />
            <Route path="/agents" element={<div className="p-6">Agents</div>} />
            <Route path="/plugins" element={<PluginListPage />} />
            <Route path="/plugins/new" element={<PluginFormPage />} />
            <Route path="/plugins/:id" element={<PluginDetailPage />} />
            <Route path="/plugins/:id/edit" element={<PluginFormPage />} />
            <Route path="/marketplace" element={<div className="p-6">Marketplace</div>} />
            <Route path="/settings" element={<div className="p-6">Settings</div>} />
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
