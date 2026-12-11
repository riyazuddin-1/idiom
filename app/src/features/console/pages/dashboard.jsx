import { Link, useOutletContext } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import Spinner from "@/components/ui/spinner";
import ErrorMessage from "@/components/ui/error-message";
import { PrimaryButton } from "@/components/ui/button";

export default function Dashboard() {
  const { organization, organizations, openOrgModal } = useOutletContext();
  const {
    data: projects,
    loading,
    error,
  } = useFetch(
    organization ? `/api/v1/organizations/${organization.id}/projects` : null,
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

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-contrast">{organization.name}</h1>
        <p className="text-sm text-text/70">Organization overview</p>
      </div>

      {error && <ErrorMessage message="Failed to load dashboard metrics." />}

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div className="p-5 rounded-bravo border border-highlight bg-foreground space-y-1">
          <div className="text-xs uppercase tracking-wider text-text/60">Organizations</div>
          <div className="text-3xl font-bold text-contrast">{organizations.length}</div>
        </div>

        <div className="p-5 rounded-bravo border border-highlight bg-foreground space-y-1">
          <div className="text-xs uppercase tracking-wider text-text/60">Projects</div>
          <div className="text-3xl font-bold text-contrast">
            {loading ? <Spinner label="Loading" /> : (projects || []).length}
          </div>
        </div>
      </div>

      <div>
        <Link
          to="/console/projects"
          className="inline-block px-4 py-2 rounded-bravo border border-highlight bg-foreground hover:bg-highlight text-sm transition-colors"
        >
          Manage projects →
        </Link>
      </div>
    </div>
  );
}
