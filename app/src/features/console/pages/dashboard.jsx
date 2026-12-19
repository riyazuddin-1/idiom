import { Link, useOutletContext } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import { AUTH_BASE } from "@/platform/config/env";
import Spinner from "@/components/ui/spinner";
import ErrorMessage from "@/components/ui/error-message";
import { PrimaryButton } from "@/components/ui/button";

export default function Dashboard() {
  const { organization, openOrgModal } = useOutletContext();

  const {
    data: projects,
    loading: projectsLoading,
    error: projectsError,
  } = useFetch(
    organization ? `/api/v1/organizations/${organization.id}/projects` : null,
  );

  const {
    data: members,
    loading: membersLoading,
    error: membersError,
  } = useFetch(
    organization ? `/api/v1/organizations/${organization.id}/members` : null,
  );

  if (!organization) {
    return (
      <div className="p-6 rounded-bravo border border-highlight bg-foreground space-y-4">
        <h2 className="text-xl font-bold text-contrast">Welcome to Idiom</h2>
        <p className="text-sm text-text/75">
          Create your first organization to start managing projects.
        </p>
        <PrimaryButton onClick={openOrgModal}>+ Create organization</PrimaryButton>
      </div>
    );
  }

  const projectList = projects || [];
  const memberList = members || [];
  const activeProjects = projectList.filter((p) => p.status === "active").length;
  const activeMembers = memberList.filter((m) => m.status === "active").length;
  const redirectCount = projectList.reduce(
    (sum, p) => sum + (p.redirect_urls?.length || 0),
    0,
  );
  const recentProjects = projectList.slice(0, 5);

  const createdRaw = organization.created_at || organization.createdAt;
  const createdLabel = createdRaw
    ? new Date(createdRaw).toLocaleDateString()
    : null;
  const isActive = organization.status === "active";
  const authOrigin = AUTH_BASE.replace(/\/api\/v1\/?$/, "");

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <div className="flex items-center gap-2.5 flex-wrap">
            <h1 className="text-2xl font-bold text-contrast">{organization.name}</h1>
            <span
              className={`text-xs px-2 py-0.5 rounded-alpha border ${
                isActive
                  ? "border-accent/40 text-accent bg-accent/10"
                  : "border-highlight text-text/60 bg-foreground"
              }`}
            >
              {organization.status}
            </span>
          </div>
          <p className="text-xs text-text/60">
            <span className="font-mono">{organization.slug}</span>
            {createdLabel && ` · Created ${createdLabel}`}
          </p>
        </div>

        <Link
          to="/console/settings"
          className="px-3 py-1.5 rounded-alpha border border-highlight bg-foreground hover:bg-highlight text-xs font-medium text-contrast transition-colors"
        >
          Organization settings
        </Link>
      </div>

      {projectsError && <ErrorMessage message="Failed to load organization projects." />}

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="p-5 rounded-bravo border border-highlight bg-foreground space-y-1">
          <div className="text-xs uppercase tracking-wider text-text/60">Projects</div>
          <div className="text-3xl font-bold text-contrast">
            {projectsLoading ? <Spinner label="Loading" /> : projectList.length}
          </div>
          {!projectsLoading && (
            <p className="text-xs text-text/60">{activeProjects} active</p>
          )}
        </div>

        <div className="p-5 rounded-bravo border border-highlight bg-foreground space-y-1">
          <div className="text-xs uppercase tracking-wider text-text/60">Members</div>
          <div className="text-3xl font-bold text-contrast">
            {membersLoading ? (
              <Spinner label="Loading" />
            ) : membersError ? (
              "—"
            ) : (
              memberList.length
            )}
          </div>
          {!membersLoading && !membersError && (
            <p className="text-xs text-text/60">{activeMembers} active</p>
          )}
        </div>

        <div className="p-5 rounded-bravo border border-highlight bg-foreground space-y-1">
          <div className="text-xs uppercase tracking-wider text-text/60">
            Configured Redirect URLs
          </div>
          <div className="text-3xl font-bold text-contrast">
            {projectsLoading ? <Spinner label="Loading" /> : redirectCount}
          </div>
          {!projectsLoading && (
            <p className="text-xs text-text/60">Across all projects</p>
          )}
        </div>
      </div>

      <div className="rounded-bravo border border-highlight bg-foreground">
        <div className="p-4 border-b border-highlight flex items-center justify-between gap-4">
          <h2 className="text-sm font-semibold text-contrast">Recent projects</h2>
          <Link
            to="/console/projects"
            className="px-3 py-1.5 rounded-alpha bg-contrast text-foreground text-xs font-semibold hover:bg-contrast-highlight transition-colors"
          >
            All projects &rarr;
          </Link>
        </div>

        {projectsLoading ? (
          <div className="p-4">
            <Spinner label="Loading projects" />
          </div>
        ) : recentProjects.length === 0 ? (
          <div className="p-4 text-sm text-text/60">
            No projects yet. Create one to start authenticating users.
          </div>
        ) : (
          <div className="divide-y divide-highlight">
            {recentProjects.map((project) => (
              <Link
                key={project.id}
                to={`/console/projects/${project.id}`}
                className="p-4 flex items-center justify-between gap-4 hover:bg-highlight/40 transition-colors"
              >
                <div className="min-w-0 space-y-0.5">
                  <div className="flex items-center gap-2">
                    <span className="font-medium text-sm text-contrast truncate">
                      {project.name}
                    </span>
                    <span
                      className={`text-xs px-2 py-0.5 rounded-alpha border ${
                        project.status === "active"
                          ? "border-accent/40 text-accent bg-accent/10"
                          : "border-highlight text-text/60 bg-background"
                      }`}
                    >
                      {project.status}
                    </span>
                  </div>
                  <p className="text-xs font-mono text-text/60 truncate">
                    {project.slug}
                  </p>
                </div>
                <span className="text-xs text-text/60 shrink-0">
                  {project.redirect_urls?.length || 0} redirect URLs →
                </span>
              </Link>
            ))}
          </div>
        )}
      </div>

      <div className="p-5 rounded-bravo border border-highlight bg-foreground space-y-3">
        <h2 className="text-sm font-semibold text-contrast">
          Integration quick reference
        </h2>
        <div className="grid grid-cols-1 gap-2 text-xs">
          <div className="flex flex-wrap items-center justify-between gap-2 py-1 border-b border-highlight/60">
            <span className="text-text/60">Auth Base URL</span>
            <code className="font-mono text-contrast">{AUTH_BASE}</code>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-2 py-1 border-b border-highlight/60">
            <span className="text-text/60">JWKS Endpoint</span>
            <code className="font-mono text-contrast">
              {authOrigin}/.well-known/jwks.json
            </code>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-2 py-1">
            <span className="text-text/60">Project Login URL</span>
            <code className="font-mono text-contrast">
              {authOrigin}/{"{project_slug}"}/login
            </code>
          </div>
        </div>
      </div>
    </div>
  );
}
