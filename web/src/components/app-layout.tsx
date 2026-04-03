import { NavLink, Outlet } from "react-router";
import { Button } from "@/components/ui/button";
import {
  Puzzle,
  Bot,
  ListTodo,
  Store,
  Settings,
  LogOut,
} from "lucide-react";
import { useLogout } from "@/hooks/use-auth";
import { useAuthStore } from "@/stores/auth-store";
import { cn } from "@/lib/utils";

const navItems = [
  { to: "/tasks", label: "Tasks", icon: ListTodo },
  { to: "/agents", label: "Agents", icon: Bot },
  { to: "/plugins", label: "Plugins", icon: Puzzle },
  { to: "/marketplace", label: "Marketplace", icon: Store },
  { to: "/settings", label: "Settings", icon: Settings },
];

export function AppLayout() {
  const logout = useLogout();
  const username = useAuthStore((s) => s.username);

  return (
    <div className="flex h-screen">
      <aside className="flex w-56 flex-col border-r bg-card">
        <div className="flex h-14 items-center border-b px-4">
          <span className="text-lg font-semibold">Fireman</span>
        </div>
        <nav className="flex-1 space-y-1 p-2">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) =>
                cn(
                  "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-accent text-accent-foreground"
                    : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
                )
              }
            >
              <item.icon className="h-4 w-4" />
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="border-t p-3">
          <div className="flex items-center justify-between">
            <span className="text-sm text-muted-foreground truncate">
              {username}
            </span>
            <Button variant="ghost" size="icon" onClick={logout} title="Logout">
              <LogOut className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </aside>
      <main className="flex-1 overflow-hidden">
        <Outlet />
      </main>
    </div>
  );
}
