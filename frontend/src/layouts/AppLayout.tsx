import {
  Activity,
  BarChart3,
  ChevronsLeft,
  ChevronsRight,
  FileClock,
  Gauge,
  GitPullRequest,
  KanbanSquare,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  Network,
  Plug,
  ShieldCheck,
  Sparkles,
  Sun,
  Users,
} from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router-dom";
import { useAuth } from "../lib/auth";
import { useTheme } from "../lib/theme";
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

const NAV: NavGroup[] = [
  {
    items: [
      { to: "/app", label: "Overview", icon: LayoutDashboard, end: true },
      { to: "/app/intelligence", label: "Intelligence", icon: Sparkles },
    ],
  },
  {
    label: "Analytics",
    items: [
      { to: "/app/engineering", label: "Engineering", icon: Gauge, roles: ENG_ROLES },
      { to: "/app/engineering/issues", label: "Issues", icon: BarChart3, roles: ENG_ROLES },
      { to: "/app/engineering/pull-requests", label: "Pull Requests", icon: GitPullRequest, roles: ENG_ROLES },
      { to: "/app/delivery", label: "Delivery", icon: KanbanSquare, roles: ENG_ROLES },
      { to: "/app/operations", label: "Operations", icon: Activity, roles: OPS_ROLES },
      { to: "/app/operations/requests", label: "Requests", icon: Activity, roles: OPS_ROLES },
      { to: "/app/operations/resolution", label: "Resolution", icon: Activity, roles: OPS_ROLES },
    ],
  },
  {
    label: "Manage",
    items: [
      { to: "/app/integrations", label: "Integrations", icon: Plug },
      { to: "/app/admin/organisation", label: "Organisation", icon: Network, roles: ADMIN_ROLES },
      { to: "/app/admin/users", label: "Users & Roles", icon: Users, roles: ADMIN_ROLES },
      { to: "/app/admin/data-quality", label: "Data Quality", icon: ShieldCheck, roles: ADMIN_ROLES },
      { to: "/app/admin/identities", label: "Identity Review", icon: ShieldCheck, roles: ADMIN_ROLES },
      { to: "/app/admin/audit-logs", label: "Audit Logs", icon: FileClock, roles: ADMIN_ROLES },
    ],
  },
];

const COLLAPSED_KEY = "workscope-sidebar-collapsed";

function pageTitle(pathname: string): string {
  let best = "";
  for (const g of NAV) {
    for (const i of g.items) {
      const exact = i.end ? pathname === i.to : pathname.startsWith(i.to);
      if (exact && i.label.length > best.length) best = i.label;
    }
  }
  if (pathname.startsWith("/app/integrations/")) return "Integration detail";
  return best || "Overview";
}

function NavItems({
  collapsed,
  onNavigate,
}: {
  collapsed: boolean;
  onNavigate?: () => void;
}) {
  const { hasRole } = useAuth();
  return (
    <nav className="flex-1 space-y-5 overflow-y-auto px-2 py-4" aria-label="Primary">
      {NAV.map((group, gi) => {
        const items = group.items.filter(
          (i) => !i.roles || hasRole(...i.roles),
        );
        if (!items.length) return null;
        return (
          <div key={gi}>
            {group.label && !collapsed && (
              <p className="px-2 pb-1.5 font-mono text-[10px] font-medium uppercase tracking-[0.18em] text-fg-3">
                {group.label}
              </p>
            )}
            <ul className="space-y-0.5">
              {items.map((item) => (
                <li key={item.to}>
                  <NavLink
                    to={item.to}
                    end={item.end}
                    title={collapsed ? item.label : undefined}
                    onClick={onNavigate}
                    className={({ isActive }) =>
                      `relative flex items-center gap-2.5 rounded-md py-1.5 text-sm transition-colors duration-150 ${
                        collapsed ? "justify-center px-2" : "px-2.5"
                      } ${
                        isActive
                          ? "bg-surface-2 font-medium text-fg"
                          : "text-fg-2 hover:bg-surface-2 hover:text-fg"
                      }`
                    }
                  >
                    {({ isActive }) => (
                      <>
                        {isActive && (
                          <span
                            className="absolute left-0 top-1/2 h-4 w-0.5 -translate-y-1/2 rounded-full bg-accent"
                            aria-hidden
                          />
                        )}
                        <item.icon className="size-4 shrink-0" aria-hidden />
                        {!collapsed && item.label}
                      </>
                    )}
                  </NavLink>
                </li>
              ))}
            </ul>
          </div>
        );
      })}
    </nav>
  );
}

function ThemeToggle() {
  const { resolved, toggle } = useTheme();
  return (
    <button
      onClick={toggle}
      aria-label={resolved === "dark" ? "Switch to light theme" : "Switch to dark theme"}
      className="rounded-md p-2 text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg"
    >
      {resolved === "dark" ? <Sun className="size-4" /> : <Moon className="size-4" />}
    </button>
  );
}

export function AppLayout() {
  const { user, logout } = useAuth();
  const location = useLocation();
  const [collapsed, setCollapsed] = useState(
    () => localStorage.getItem(COLLAPSED_KEY) === "1",
  );
  const [mobileOpen, setMobileOpen] = useState(false);
  const title = useMemo(() => pageTitle(location.pathname), [location.pathname]);

  useEffect(() => {
    localStorage.setItem(COLLAPSED_KEY, collapsed ? "1" : "0");
  }, [collapsed]);

  useEffect(() => setMobileOpen(false), [location.pathname]);

  const sidebar = (isMobile: boolean) => (
    <aside
      className={`flex h-full flex-col border-r border-line bg-band transition-[width] duration-200 ${
        isMobile ? "w-60" : collapsed ? "w-16" : "w-60"
      }`}
    >
      <div
        className={`flex items-center border-b border-line ${
          isMobile || !collapsed ? "px-4" : "justify-center px-2"
        } h-14`}
      >
        <NavLink to="/" className="flex items-center gap-2">
          <span className="brand-gradient inline-block size-5 rounded-[5px]" aria-hidden />
          {(isMobile || !collapsed) && (
            <span className="font-semibold tracking-tight">WorkScope</span>
          )}
        </NavLink>
      </div>
      <NavItems
        collapsed={!isMobile && collapsed}
        onNavigate={isMobile ? () => setMobileOpen(false) : undefined}
      />
      <div className={`border-t border-line p-3 ${!isMobile && collapsed ? "flex justify-center" : ""}`}>
        {isMobile || !collapsed ? (
          <>
            <p className="truncate text-sm font-medium">{user?.display_name}</p>
            <p className="truncate text-xs text-fg-3">{user?.roles.join(", ")}</p>
            <button
              onClick={() => void logout()}
              className="mt-2 flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-sm text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg"
            >
              <LogOut className="size-4" aria-hidden />
              Sign out
            </button>
          </>
        ) : (
          <button
            onClick={() => void logout()}
            title="Sign out"
            className="rounded-md p-2 text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg"
          >
            <LogOut className="size-4" aria-hidden />
          </button>
        )}
      </div>
    </aside>
  );

  return (
    <div className="flex min-h-screen bg-bg text-fg">
      <div className="hidden shrink-0 md:block">{sidebar(false)}</div>

      {mobileOpen && (
        <div className="fixed inset-0 z-40 md:hidden">
          <div
            className="absolute inset-0 bg-bg/70 backdrop-blur-sm"
            onClick={() => setMobileOpen(false)}
            aria-hidden
          />
          <div className="absolute inset-y-0 left-0">{sidebar(true)}</div>
        </div>
      )}

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-line bg-bg/80 px-4 backdrop-blur md:px-6">
          <div className="flex items-center gap-2">
            <button
              className="rounded-md p-2 text-fg-2 hover:bg-surface-2 hover:text-fg md:hidden"
              onClick={() => setMobileOpen(true)}
              aria-label="Open navigation"
            >
              <Menu className="size-4" />
            </button>
            <nav className="flex items-center gap-1.5 text-sm" aria-label="Breadcrumb">
              <span className="font-mono text-xs text-fg-3">workscope</span>
              <span className="text-fg-3" aria-hidden>/</span>
              <span className="font-medium text-fg">{title}</span>
            </nav>
          </div>
          <div className="flex items-center gap-1">
            <ThemeToggle />
            <button
              className="hidden rounded-md p-2 text-fg-2 transition-colors hover:bg-surface-2 hover:text-fg md:block"
              onClick={() => setCollapsed((c) => !c)}
              aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            >
              {collapsed ? (
                <ChevronsRight className="size-4" />
              ) : (
                <ChevronsLeft className="size-4" />
              )}
            </button>
          </div>
        </header>
        <main className="min-w-0 flex-1 p-4 md:p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
