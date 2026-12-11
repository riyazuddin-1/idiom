import { useState } from "react";
import { Link, useNavigate, useOutletContext, useParams } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import { deleteProject, updateProject } from "@/features/projects/api";
import Button, { PrimaryButton } from "@/components/ui/button";
import PowerInput from "@/components/ui/input";
import ErrorMessage from "@/components/ui/error-message";
import Spinner from "@/components/ui/spinner";
import { Dialog } from "@/components/ui/modal";
import BackIcon from "@/components/ui/icons/back";

export default function ProjectDetail() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const { organization } = useOutletContext();

  const {
    data: project,
    loading,
    error,
    refetch,
  } = useFetch(
    organization && projectId
      ? `/api/v1/organizations/${organization.id}/projects/${projectId}`
      : null,
  );

  const [editing, setEditing] = useState(false);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [redirectUrls, setRedirectUrls] = useState([]);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState(null);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [deleting, setDeleting] = useState(false);

  if (!organization) {
    return <p className="text-sm text-text/70">Select an organization first.</p>;
  }

  if (loading) return <Spinner label="Loading project" />;
  if (error || !project) {
    return <ErrorMessage message="Failed to load project." />;
  }

  const handleSave = async (e) => {
    e.preventDefault();
    setSaving(true);
    setSaveError(null);

    try {
      await updateProject(organization.id, project.id, {
        name,
        description,
        redirect_urls: redirectUrls,
      });
      setEditing(false);
      refetch();
    } catch (err) {
      setSaveError(err.message || "Failed to update project.");
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    setDeleting(true);
    try {
      await deleteProject(organization.id, project.id);
      navigate("/console/projects");
    } catch (err) {
      setSaveError(err.message || "Failed to delete project.");
      setConfirmDelete(false);
    } finally {
      setDeleting(false);
    }
  };

  const handleRedirectChange = (index, field, value) => {
    setRedirectUrls((prev) =>
      prev.map((item, i) => (i === index ? { ...item, [field]: value } : item)),
    );
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <Link
            to="/console/projects"
            className="p-2 rounded-bravo border border-highlight hover:bg-highlight"
          >
            <BackIcon size="18px" />
          </Link>
          <div>
            <h1 className="text-2xl font-bold text-contrast">{project.name}</h1>
            <p className="text-xs text-text/60">{project.id}</p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          {!editing && (
            <Button
              onClick={() => {
                setName(project.name || "");
                setDescription(project.description || "");
                setRedirectUrls(project.redirect_urls || []);
                setSaveError(null);
                setEditing(true);
              }}
              className="px-4 py-2 text-sm rounded-bravo border border-highlight hover:bg-highlight"
            >
              Edit
            </Button>
          )}
          <Button
            onClick={() => setConfirmDelete(true)}
            className="px-4 py-2 text-sm rounded-bravo border border-red-500/40 text-red-400 hover:bg-red-500/10"
          >
            Delete
          </Button>
        </div>
      </div>

      <ErrorMessage message={saveError} />

      {editing ? (
        <form
          onSubmit={handleSave}
          className="p-6 rounded-bravo border border-highlight bg-foreground space-y-4"
        >
          <PowerInput
            id="edit-project-name"
            label="Project name"
            value={name}
            onChange={setName}
            required
          />
          <PowerInput
            id="edit-project-description"
            label="Description"
            value={description}
            onChange={setDescription}
          />

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium">Redirect URLs</span>
              <Button
                onClick={() =>
                  setRedirectUrls((prev) => [...prev, { device: "web", url: "" }])
                }
                className="text-xs px-2 py-1 border border-highlight rounded-bravo"
              >
                + Add URL
              </Button>
            </div>

            {redirectUrls.map((item, idx) => (
              <div key={idx} className="flex gap-2 items-center">
                <select
                  value={item.device}
                  onChange={(e) => handleRedirectChange(idx, "device", e.target.value)}
                  className="bg-background border border-highlight rounded-lg p-2 text-sm"
                >
                  <option value="web">web</option>
                  <option value="mobile">mobile</option>
                </select>
                <PowerInput
                  value={item.url}
                  onChange={(val) => handleRedirectChange(idx, "url", val)}
                  placeholder="https://example.com/callback"
                />
                <Button
                  onClick={() =>
                    setRedirectUrls((prev) => prev.filter((_, i) => i !== idx))
                  }
                  className="text-xs text-red-400 px-2"
                >
                  Remove
                </Button>
              </div>
            ))}
          </div>

          <div className="flex gap-2 justify-end">
            <Button
              onClick={() => {
                setEditing(false);
                setName(project.name || "");
                setDescription(project.description || "");
                setRedirectUrls(project.redirect_urls || []);
              }}
              className="px-4 py-2 text-sm border border-highlight rounded-bravo"
            >
              Cancel
            </Button>
            <PrimaryButton type="submit" disabled={saving}>
              {saving ? "Saving..." : "Save changes"}
            </PrimaryButton>
          </div>
        </form>
      ) : (
        <div className="p-6 rounded-bravo border border-highlight bg-foreground space-y-4">
          <div>
            <div className="text-xs text-text/60">Slug</div>
            <div className="text-sm text-contrast">{project.slug}</div>
          </div>
          <div>
            <div className="text-xs text-text/60">Description</div>
            <div className="text-sm text-contrast">
              {project.description || "No description"}
            </div>
          </div>
          <div>
            <div className="text-xs text-text/60 mb-1">Redirect URLs</div>
            {(project.redirect_urls || []).length === 0 ? (
              <div className="text-sm text-text/60">None configured</div>
            ) : (
              <ul className="space-y-1 text-sm">
                {project.redirect_urls.map((item, idx) => (
                  <li key={idx} className="flex gap-2">
                    <span className="px-2 py-0.5 rounded-bravo bg-background border border-highlight text-xs">
                      {item.device}
                    </span>
                    <span className="text-contrast break-all">{item.url}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      )}

      {confirmDelete && (
        <Dialog
          onClose={() => setConfirmDelete(false)}
          title="Delete project"
          description={`Are you sure you want to delete "${project.name}"? This cannot be undone.`}
          actionLabel="Delete"
          onAction={handleDelete}
          loading={deleting}
        />
      )}
    </div>
  );
}
