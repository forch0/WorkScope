import { Navigate, Route, Routes } from "react-router-dom";
import { Suspense, lazy, type ReactElement } from "react";
import { useAuth } from "./lib/auth";
import { AppLayout } from "./layouts/AppLayout";
import { LoginPage } from "./pages/LoginPage";
import { LandingPage } from "./pages/LandingPage";
import { LoadingState } from "./components/states";

// Route-level code-splitting — each page chunk loads on first visit.
const OverviewPage = lazy(() =>
  import("./pages/OverviewPage").then((m) => ({ default: m.OverviewPage })),
);
const EngOverviewPage = lazy(() =>
  import("./pages/engineering/OverviewPage").then((m) => ({ default: m.EngOverviewPage })),
);
const EngIssuesPage = lazy(() =>
  import("./pages/engineering/IssuesPage").then((m) => ({ default: m.EngIssuesPage })),
);
const EngPrsPage = lazy(() =>
  import("./pages/engineering/PullRequestsPage").then((m) => ({ default: m.EngPrsPage })),
);
const OpsOverviewPage = lazy(() =>
  import("./pages/operations/OverviewPage").then((m) => ({ default: m.OpsOverviewPage })),
);
const OpsRequestsPage = lazy(() =>
  import("./pages/operations/RequestsPage").then((m) => ({ default: m.OpsRequestsPage })),
);
const OpsResolutionPage = lazy(() =>
  import("./pages/operations/ResolutionPage").then((m) => ({ default: m.OpsResolutionPage })),
);
const IntegrationsPage = lazy(() =>
  import("./pages/integrations/IntegrationsPage").then((m) => ({ default: m.IntegrationsPage })),
);
const IntegrationDetailPage = lazy(() =>
  import("./pages/integrations/DetailPage").then((m) => ({ default: m.IntegrationDetailPage })),
);
const AdminUsersPage = lazy(() =>
  import("./pages/admin/UsersPage").then((m) => ({ default: m.AdminUsersPage })),
);
const AdminDataQualityPage = lazy(() =>
  import("./pages/admin/DataQualityPage").then((m) => ({ default: m.AdminDataQualityPage })),
);
const AdminIdentitiesPage = lazy(() =>
  import("./pages/admin/IdentitiesPage").then((m) => ({ default: m.AdminIdentitiesPage })),
);
const AdminAuditLogsPage = lazy(() =>
  import("./pages/admin/AuditLogsPage").then((m) => ({ default: m.AdminAuditLogsPage })),
);
const AdminOrganisationPage = lazy(() =>
  import("./pages/admin/OrganisationPage").then((m) => ({ default: m.AdminOrganisationPage })),
);
const IntelligencePage = lazy(() =>
  import("./pages/IntelligencePage").then((m) => ({ default: m.IntelligencePage })),
);
const DeliveryPage = lazy(() =>
  import("./pages/delivery/DeliveryPage").then((m) => ({ default: m.DeliveryPage })),
);

function RequireAuth({ children }: { children: ReactElement }) {
  const { user, loading } = useAuth();
  if (loading) return <LoadingState label="Restoring session" />;
  if (!user) return <Navigate to="/login" replace />;
  return children;
}

export default function App() {
  return (
    <Suspense fallback={<LoadingState />}>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/app"
          element={
            <RequireAuth>
              <AppLayout />
            </RequireAuth>
          }
        >
          <Route index element={<OverviewPage />} />
          <Route path="intelligence" element={<IntelligencePage />} />
          <Route path="engineering" element={<EngOverviewPage />} />
          <Route path="engineering/issues" element={<EngIssuesPage />} />
          <Route path="engineering/pull-requests" element={<EngPrsPage />} />
          <Route path="delivery" element={<DeliveryPage />} />
          <Route path="operations" element={<OpsOverviewPage />} />
          <Route path="operations/requests" element={<OpsRequestsPage />} />
          <Route path="operations/resolution" element={<OpsResolutionPage />} />
          <Route path="integrations" element={<IntegrationsPage />} />
          <Route path="integrations/:id" element={<IntegrationDetailPage />} />
          <Route path="admin/users" element={<AdminUsersPage />} />
          <Route path="admin/data-quality" element={<AdminDataQualityPage />} />
          <Route path="admin/identities" element={<AdminIdentitiesPage />} />
          <Route path="admin/audit-logs" element={<AdminAuditLogsPage />} />
          <Route path="admin/organisation" element={<AdminOrganisationPage />} />
          <Route path="*" element={<Navigate to="/app" replace />} />
        </Route>
      </Routes>
    </Suspense>
  );
}
