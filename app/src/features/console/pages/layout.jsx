import { useState } from "react";
import { Navigate, Outlet } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import { isAuthenticated, isMockAuthEnabled } from "@/platform/api/auth";
import { logout } from "@/features/account/api";
import Sidebar from "@/components/ui/sidebar";
import SidebarProfile from "@/components/profile";
import Spinner from "@/components/ui/spinner";
import ChevronIcon from "@/components/ui/icons/chevron";
import OrgSwitcherModal from "@/features/console/components/org-switcher-modal";

const ORG_STORAGE_KEY = "idiom_organization_id";

export default function ConsoleLayout({ onLogin }) {
  const authenticated = isAuthenticated();
  const {
    data: organizations,
    loading,
    error,
    refetch,
  } = useFetch(authenticated ? "/api/v1/organizations" : null);

  const [selectedOrgId, setSelectedOrgId] = useState(() =>
    sessionStorage.getItem(ORG_STORAGE_KEY),
  );
  const [modalOpen, setModalOpen] = useState(false);

  const selectedOrg =
    (organizations &&
      selectedOrgId &&
      organizations.find((org) => org.id === selectedOrgId)) ||
    (organizations && organizations[0]) ||
    null;

  if (!authenticated && !isMockAuthEnabled()) {
    if (onLogin) {
      onLogin();
      return null;
    }
    return <Navigate to="/" replace />;
  }

  const handleSelectOrg = (org) => {
    setSelectedOrgId(org.id);
    sessionStorage.setItem(ORG_STORAGE_KEY, org.id);
  };

  const handleCreatedOrg = (org) => {
    handleSelectOrg(org);
    refetch();
  };

  const handleSignOut = async () => {
    await logout();
    sessionStorage.removeItem(ORG_STORAGE_KEY);
    window.location.href = "/";
  };

  const sidebarGroups = [
    {
      name: "Console",
      links: [
        { href: "/console", label: "Overview" },
        {
          href: "/console/projects",
          label: "Projects",
          isActive: (pathname) => pathname.startsWith("/console/projects"),
        },
      ],
    },
    {
      name: "Workspace",
      links: [
        { href: "/console/members", label: "Members" },
        { href: "/console/settings", label: "Settings" },
      ],
    },
  ];

  const header = (
    <div className="mb-6 space-y-3">
      <div className="flex items-center justify-between">
        <span className="font-bold text-lg text-contrast tracking-tight">
          Idiom
        </span>
      </div>

      <button
        type="button"
        onClick={() => setModalOpen(true)}
        className="w-full flex items-center justify-between px-3 py-2 rounded-bravo border border-highlight bg-background hover:border-contrast transition-colors cursor-pointer"
      >
        <span className="truncate text-sm font-medium text-contrast">
          {selectedOrg
            ? selectedOrg.name
            : loading
              ? "Loading..."
              : "Select organization"}
        </span>
        <ChevronIcon size="16px" up down />
      </button>
    </div>
  );

  return (
    <div className="min-h-screen bg-background text-text flex">
      <Sidebar
        groups={sidebarGroups}
        header={header}
        footer={<SidebarProfile onSignOut={handleSignOut} />}
        width="260px"
        className="border-r border-highlight shrink-0"
      />

      <main className="flex-1 p-8 max-w-5xl">
        {loading && !selectedOrg ? (
          <Spinner label="Loading workspace" />
        ) : (
          <Outlet
            context={{
              organization: selectedOrg,
              organizations: organizations || [],
              refetchOrganizations: refetch,
              openOrgModal: () => setModalOpen(true),
            }}
          />
        )}
      </main>

      {modalOpen && (
        <OrgSwitcherModal
          organizations={organizations}
          loading={loading}
          error={error}
          currentOrgId={selectedOrg?.id}
          onSelect={handleSelectOrg}
          onCreated={handleCreatedOrg}
          onClose={() => setModalOpen(false)}
        />
      )}
    </div>
  );
}
