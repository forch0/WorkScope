import { Navigate, Route, Routes } from "react-router-dom";
import { useAuth } from "./lib/auth";
import { AppLayout } from "./layouts/AppLayout";
import { LoginPage } from "./pages/LoginPage";
import { OverviewPage } from "./pages/OverviewPage";
import { EngOverviewPage } from "./pages/engineering/OverviewPage";
import { EngIssuesPage } from "./pages/engineering/IssuesPage";
import { EngPrsPage } from "./pages/engineering/PullRequestsPage";
import { OpsOverviewPage } from "./pages/operations/OverviewPage";
import { OpsRequestsPage } from "./pages/operations/RequestsPage";
import { OpsResolutionPage } from "./pages/operations/ResolutionPage";
import { IntegrationsPage } from "./pages/integrations/IntegrationsPage";
import { IntegrationDetailPage } from "./pages/integrations/DetailPage";
import { AdminUsersPage } from "./pages/admin/UsersPage";
import { AdminDataQualityPage } from "./pages/admin/DataQualityPage";
import { AdminIdentitiesPage } from "./pages/admin/IdentitiesPage";
import { PlaceholderPage } from "./pages/PlaceholderPage";
import { LoadingState } from "./components/states";
import type { ReactElement } from "react";

function RequireAuth({ children }: { children: ReactElement }) {
  const { user, loading } = useAuth();
  if (loading) return <LoadingState label="Restoring session" />;
  if (!user) return <Navigate to="/login" replace />;
  return children;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        element={
          <RequireAuth>
            <AppLayout />
          </RequireAuth>
        }
      >
        <Route index element={<OverviewPage />} />
        <Route path="intelligence" element={<PlaceholderPage title="AI Analyst" note="Arrives in Phase 5 once /intelligence/* endpoints exist." />} />
        <Route path="engineering" element={<EngOverviewPage />} />
        <Route path="engineering/issues" element={<EngIssuesPage />} />
        <Route path="engineering/pull-requests" element={<EngPrsPage />} />
        <Route path="delivery" element={<PlaceholderPage title="Delivery" note="Requires the Jira integration — lands in Phase 7." />} />
        <Route path="operations" element={<OpsOverviewPage />} />
        <Route path="operations/requests" element={<OpsRequestsPage />} />
        <Route path="operations/resolution" element={<OpsResolutionPage />} />
        <Route path="integrations" element={<IntegrationsPage />} />
        <Route path="integrations/:id" element={<IntegrationDetailPage />} />
        <Route path="admin/users" element={<AdminUsersPage />} />
        <Route path="admin/data-quality" element={<AdminDataQualityPage />} />
        <Route path="admin/identities" element={<AdminIdentitiesPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}
