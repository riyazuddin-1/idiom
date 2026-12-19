import { useState } from "react";
import { Link, useOutletContext } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import { createProject } from "@/features/projects/api";
import { PrimaryButton } from "@/components/ui/button";
import PowerInput from "@/components/ui/input";
import ErrorMessage from "@/components/ui/error-message";
import Spinner from "@/components/ui/spinner";
import Modal from "../../../components/ui/modal";
import Button from "../../../components/ui/button";

export default function ProjectsList() {
  const { organization } = useOutletContext();
  const {
    data: projects,
    loading,
    error,
    refetch,
  } = useFetch(
    organization ? `/api/v1/organizations/${organization.id}/projects` : null,
  );

  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState("");
  const [creating, setCreating] = useState(false);
  const [formError, setFormError] = useState(null);

  if (!organization) {
    return (
      <p className="text-sm text-text/70">
        Select or create an organization first.
      </p>
    );
  }

  const handleCreate = async (e) => {
    e.preventDefault();
    setCreating(true);
    setFormError(null);

    try {
      await createProject(organization.id, { name });
      setName("");
      setShowForm(false);
      refetch();
    } catch (err) {
      setFormError(err.message || "Failed to create project.");
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-contrast">Projects</h1>
          <p className="text-sm text-text/70">
            Each product gets a dedicated auth workspace.
          </p>
        </div>
        <PrimaryButton onClick={() => setShowForm((v) => !v)}>
          + Create
        </PrimaryButton>
      </div>

      {showForm && (
        <Modal onClose={() => setShowForm(false)}>
          <form onSubmit={handleCreate} className="space-y-4">
            <PowerInput
              id="project-name"
              label="Project name"
              value={name}
              onChange={setName}
              required
              autoFocus
            />
            <ErrorMessage message={formError} />
            <div className="flex gap-2 text-sm">
              <Button
                className="ms-auto rounded-alpha bg-element border border-highlight p-2 px-4"
                onClick={() => setShowForm(false)}
              >
                Cancel
              </Button>
              <PrimaryButton type="submit" disabled={creating}>
                {creating ? "Creating..." : "Create project"}
              </PrimaryButton>
            </div>
          </form>
        </Modal>
      )}

      {loading && <Spinner label="Loading projects" />}
      {error && <ErrorMessage message="Failed to load projects." />}

      {!loading && !error && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {(projects || []).map((project) => (
            <Link
              key={project.id}
              to={`/console/projects/${project.id}`}
              className="p-5 rounded-bravo border border-highlight bg-foreground hover:border-contrast transition-colors flex items-center justify-between"
            >
              <div>
                <div className="font-semibold text-contrast">
                  {project.name}
                </div>
                <div className="text-xs text-text/60 mt-1">{project.slug}</div>
              </div>
              <span className="text-xs px-2 py-0.5 rounded-alpha border border-highlight bg-background capitalize">
                {project.status || "active"}
              </span>
            </Link>
          ))}
          {(!projects || projects.length === 0) && (
            <p className="text-sm text-text/60">
              No projects in this organization yet.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
