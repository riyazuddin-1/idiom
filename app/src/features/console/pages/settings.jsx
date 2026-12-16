import { useEffect, useState } from "react";
import { useNavigate, useOutletContext } from "react-router-dom";
import {
  deleteOrganization,
  updateOrganization,
  updateOrganizationStatus,
} from "@/features/console/api";
import slugify from "@/lib/generate";
import Button, { PrimaryButton } from "@/components/ui/button";
import PowerInput from "@/components/ui/input";
import { Dialog } from "@/components/ui/modal";
import ErrorMessage from "@/components/ui/error-message";

export default function OrganizationSettingsPage() {
  const { organization, refetchOrganizations } = useOutletContext();
  const navigate = useNavigate();

  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [saving, setSaving] = useState(false);
  const [statusLoading, setStatusLoading] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!organization) return;
    setName(organization.name || "");
    setSlug(organization.slug || "");
    setSlugEdited(false);
    setError("");
    setMessage("");
  }, [organization]);

  if (!organization) {
    return (
      <p className="text-sm text-text/70">Select an organization to manage settings.</p>
    );
  }

  const handleNameChange = (value) => {
    setName(value);
    if (!slugEdited) {
      setSlug(slugify(value));
    }
  };

  const handleSave = async (e) => {
    e.preventDefault();
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await updateOrganization(organization.id, { name, slug });
      await refetchOrganizations();
      setMessage("Organization updated.");
    } catch (err) {
      setError(err.message || "Failed to update organization");
    } finally {
      setSaving(false);
    }
  };

  const handleToggleStatus = async () => {
    const nextStatus = organization.status === "active" ? "inactive" : "active";
    setStatusLoading(true);
    setError("");
    setMessage("");
    try {
      await updateOrganizationStatus(organization.id, nextStatus);
      await refetchOrganizations();
      setMessage(`Organization marked as ${nextStatus}.`);
    } catch (err) {
      setError(err.message || "Failed to update organization status");
    } finally {
      setStatusLoading(false);
    }
  };

  const handleDelete = async () => {
    setDeleting(true);
    setError("");
    try {
      await deleteOrganization(organization.id);
      sessionStorage.removeItem("idiom_organization_id");
      await refetchOrganizations();
      setConfirmDelete(false);
      navigate("/console");
    } catch (err) {
      setError(err.message || "Failed to delete organization");
    } finally {
      setDeleting(false);
    }
  };

  const isActive = organization.status === "active";

  return (
    <div className="space-y-8 max-w-xl">
      <div>
        <h1 className="text-2xl font-bold text-contrast">Organization Settings</h1>
        <p className="text-sm text-text/70 mt-1">
          Configure general details and lifecycle for {organization.name}.
        </p>
      </div>

      <ErrorMessage message={error} />
      {message && (
        <p className="rounded-bravo border border-accent/40 bg-accent/10 p-2 text-sm text-accent">
          {message}
        </p>
      )}

      <form
        onSubmit={handleSave}
        className="p-5 rounded-bravo border border-highlight bg-foreground space-y-4"
      >
        <h2 className="text-base font-semibold text-contrast">General</h2>
        <PowerInput
          id="org-name"
          label="Name"
          value={name}
          onChange={handleNameChange}
          required
          disabled={saving}
        />
        <PowerInput
          id="org-slug"
          label="Slug"
          value={slug}
          onChange={(value) => {
            setSlugEdited(true);
            setSlug(slugify(value));
          }}
          required
          disabled={saving}
        />
        <div className="flex justify-end">
          <PrimaryButton type="submit" disabled={saving}>
            {saving ? "Saving..." : "Save changes"}
          </PrimaryButton>
        </div>
      </form>

      <div className="p-5 rounded-bravo border border-highlight bg-foreground flex items-center justify-between gap-4">
        <div>
          <h2 className="text-base font-semibold text-contrast">Status</h2>
          <p className="text-sm text-text/70">
            Current status: <span className="font-medium text-contrast">{organization.status}</span>
          </p>
        </div>
        <Button
          onClick={handleToggleStatus}
          disabled={statusLoading}
          className="px-4 py-2 text-sm rounded-alpha border border-highlight hover:bg-highlight"
        >
          {statusLoading
            ? "Updating..."
            : isActive
              ? "Deactivate"
              : "Activate"}
        </Button>
      </div>

      <div className="p-5 rounded-bravo border border-danger/40 bg-danger/5 flex items-center justify-between gap-4">
        <div>
          <h2 className="text-base font-semibold text-danger">Delete organization</h2>
          <p className="text-sm text-text/70">
            Permanently remove this organization and its access.
          </p>
        </div>
        <Button
          onClick={() => setConfirmDelete(true)}
          className="px-4 py-2 text-sm rounded-alpha bg-danger-action text-contrast hover:opacity-90"
        >
          Delete
        </Button>
      </div>

      {confirmDelete && (
        <Dialog
          title="Delete organization"
          description={`Are you sure you want to delete "${organization.name}"? This action cannot be undone.`}
          actionLabel="Delete"
          loading={deleting}
          onAction={handleDelete}
          onClose={() => setConfirmDelete(false)}
          actionClassName="bg-danger-action text-contrast hover:opacity-90"
        />
      )}
    </div>
  );
}
