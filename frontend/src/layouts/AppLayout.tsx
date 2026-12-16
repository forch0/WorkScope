import { Button } from "@heroui/react";
import {
  Activity,
  BarChart3,
  FileClock,
  Gauge,
  GitPullRequest,
  KanbanSquare,
  LayoutDashboard,
  LogOut,
  Network,
  Plug,
  ShieldCheck,
  Sparkles,
  Users,
} from "lucide-react";
import { NavLink, Outlet } from "react-router-dom";
import { useAuth } from "../lib/auth";
import type { Role } from "../lib/types";

const ENG_ROLES: Role[] = ["administrator", "executive", "engineering_analyst", "viewer"];
const OPS_ROLES: Role[] = [...ENG_ROLES, "operations_analyst", "department_manager"];
const ADMIN_ROLES: Role[] = ["administrator"];

interface NavItem {
  to: string;
  label: string;
  icon: typeof LayoutDashboard;
  end?: boolean;
  roles?: Role[];
}

interface NavGroup {
  label?: string;
  items: NavItem[];
}

// Nav items are *hidden* by role, not just routes guarded — the tree per §8.1.
const NAV: NavGroup[] = [
  {
    items: [
      { to: "/", label: "Overview", icon: LayoutDashboard, end: true },
      { to: "/intelligence", label: "Intelligence", icon: Sparkles },
    ],
  },
  {
    label: "Analytics",
    items: [
      { to: "/engineering", label: "Engineering", icon: Gauge, roles: ENG_ROLES },
      { to: "/engineering/issues", label: "Issues", icon: BarChart3, roles: ENG_ROLES },
      { to: "/engineering/pull-requests", label: "Pull Requests", icon: GitPullRequest, roles: ENG_ROLES },
      { to: "/delivery", label: "Delivery", icon: KanbanSquare, roles: ENG_ROLES },
      { to: "/operations", label: "Operations", icon: Activity, roles: OPS_ROLES },
      { to: "/operations/requests", label: "Requests", icon: Activity, roles: OPS_ROLES },
      { to: "/operations/resolution", label: "Resolution", icon: Activity, roles: OPS_ROLES },
    ],
  },
  {
    label: "Manage",
    items: [
      { to: "/integrations", label: "Integrations", icon: Plug },
      { to: "/admin/organisation", label: "Organisation", icon: Network, roles: ADMIN_ROLES },
      { to: "/admin/users", label: "Users & Roles", icon: Users, roles: ADMIN_ROLES },
      { to: "/admin/data-quality", label: "Data Quality", icon: ShieldCheck, roles: ADMIN_ROLES },
      { to: "/admin/identities", label: "Identity Review", icon: ShieldCheck, roles: ADMIN_ROLES },
      { to: "/admin/audit-logs", label: "Audit Logs", icon: FileClock, roles: ADMIN_ROLES },
    ],
  },
];

export function AppLayout() {
  const { user, logout, hasRole } = useAuth();

  const visible = (item: NavItem) =>
    !item.roles || hasRole(...item.roles);

  return (
    <div className="flex min-h-screen">
      <aside className="flex w-56 shrink-0 flex-col border-r border-default-200 bg-surface">
        <div className="px-4 py-4">
          <span className="text-lg font-semibold tracking-tight">WorkScope</span>
        </div>
        <nav className="flex-1 space-y-4 px-2" aria-label="Primary">
          {NAV.map((group, gi) => {
            const items = group.items.filter(visible);
            if (!items.length) return null;
            return (
              <div key={gi}>
                {group.label && (
                  <p className="px-2 pb-1 text-xs font-medium uppercase tracking-wide text-default-400">
                    {group.label}
                  </p>
                )}
                <ul className="space-y-0.5">
                  {items.map((item) => (
                    <li key={item.to}>
                      <NavLink
                        to={item.to}
                        end={item.end}
                        className={({ isActive }) =>
                          `flex items-center gap-2 rounded-md px-2 py-1.5 text-sm transition-colors ${
                            isActive
                              ? "bg-accent/10 font-medium text-accent"
                              : "text-default-600 hover:bg-default-100 hover:text-foreground"
                          }`
                        }
                      >
                        <item.icon className="size-4" aria-hidden />
                        {item.label}
                      </NavLink>
                    </li>
                  ))}
                </ul>
              </div>
            );
          })}
        </nav>
        <div className="border-t border-default-200 p-3">
          <p className="truncate text-sm font-medium">{user?.display_name}</p>
          <p className="truncate text-xs text-default-500">
            {user?.roles.join(", ")}
          </p>
          <Button
            variant="ghost"
            size="sm"
            className="mt-2 w-full justify-start"
            onPress={() => void logout()}
          >
            <LogOut className="size-4" aria-hidden />
            Sign out
          </Button>
        </div>
      </aside>
      <main className="min-w-0 flex-1 bg-background p-6">
        <Outlet />
      </main>
    </div>
  );
}
