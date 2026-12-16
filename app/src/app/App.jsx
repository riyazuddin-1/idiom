import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { isMockAuthEnabled } from "@/platform/api/auth";
import { AUTH_LOGIN_URL } from "@/platform/config/env";
import Callback from "@/features/auth/pages/callback";
import ConsoleLayout from "@/features/console/pages/layout";
import Dashboard from "@/features/console/pages/dashboard";
import MembersPage from "@/features/console/pages/members";
import OrganizationSettingsPage from "@/features/console/pages/settings";
import ProjectsList from "@/features/projects/pages/list";
import ProjectDetail from "@/features/projects/pages/detail";
import HomePage from "@/features/home/pages/home";

export default function App() {
  const mockAuthEnabled = isMockAuthEnabled();

  return (
    <>
      {mockAuthEnabled && (
        <div className="bg-amber-500/20 border-b border-amber-500/40 text-amber-200 text-xs text-center py-1">
          Development mode: mock auth enabled
        </div>
      )}

      <BrowserRouter>
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/callback" element={<Callback />} />
          <Route
            path="/console"
            element={
              <ConsoleLayout onLogin={() => (window.location.href = AUTH_LOGIN_URL)} />
            }
          >
            <Route index element={<Dashboard />} />
            <Route path="projects" element={<ProjectsList />} />
            <Route path="projects/:projectId" element={<ProjectDetail />} />
            <Route path="members" element={<MembersPage />} />
            <Route path="settings" element={<OrganizationSettingsPage />} />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </>
  );
}
