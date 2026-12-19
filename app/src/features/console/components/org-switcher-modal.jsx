import { useState } from "react";
import Modal from "@/components/ui/modal";
import Button, { PrimaryButton } from "@/components/ui/button";
import PowerInput from "@/components/ui/input";
import ErrorMessage from "@/components/ui/error-message";
import Spinner from "@/components/ui/spinner";
import BackIcon from "@/components/ui/icons/back";
import slugify from "@/lib/generate";
import { createOrganization } from "@/features/console/api";

export default function OrgSwitcherModal({
  organizations,
  loading,
  error,
  currentOrgId,
  onSelect,
  onCreated,
  onAcceptInvite,
  onDeclineInvite,
  onClose,
}) {
  const [showForm, setShowForm] = useState(false);
  const [direction, setDirection] = useState("forward");
  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [creating, setCreating] = useState(false);
  const [formError, setFormError] = useState(null);

  const openForm = () => {
    setDirection("forward");
    setShowForm(true);
  };

  const closeForm = () => {
    setDirection("back");
    setShowForm(false);
  };

  const handleNameChange = (value) => {
    setName(value);
    if (!slugEdited) {
      setSlug(slugify(value));
    }
  };

  const handleSlugChange = (value) => {
    setSlugEdited(true);
    setSlug(slugify(value));
  };

  const handleCreate = async (e) => {
    e.preventDefault();
    setCreating(true);
    setFormError(null);

    try {
      const created = await createOrganization({ name, slug });
      setName("");
      setSlug("");
      setSlugEdited(false);
      closeForm();
      onCreated(created);
    } catch (err) {
      setFormError(err.message || "Failed to create organization.");
    } finally {
      setCreating(false);
    }
  };

  return (
    <Modal
      onClose={onClose}
      title={
        showForm ? (
          <span className="flex items-center gap-2">
            <Button type="button" onClick={closeForm} ariaLabel="Back">
              <BackIcon size="18px" />
            </Button>
            New Organization
          </span>
        ) : (
          "Organizations"
        )
      }
    >
      {showForm ? (
        <form
          onSubmit={handleCreate}
          className={`flex flex-col gap-3 ${
            direction === "forward" ? "animate-slide-in-right" : "animate-slide-in-left"
          }`}
        >
          <PowerInput
            id="org-name"
            label="Organization name"
            value={name}
            onChange={handleNameChange}
            required
            autoFocus
          />
          <PowerInput
            id="org-slug"
            label="Slug"
            value={slug}
            onChange={handleSlugChange}
          />
          <ErrorMessage message={formError} />
          <PrimaryButton type="submit" disabled={creating} className="w-full">
            {creating ? "Creating..." : "Create organization"}
          </PrimaryButton>
        </form>
      ) : (
        <div className="flex flex-col gap-3">
          {loading && <Spinner label="Loading organizations" />}
          {error && <ErrorMessage message="Failed to load organizations." />}

          {!loading && !error && (
            <ul className="flex flex-col gap-1 max-h-60 overflow-y-auto">
              {(organizations || []).map((org) => {
                const invited = org.membership_status === "invited";
                const active = org.id === currentOrgId;

                if (invited) {
                  return (
                    <li
                      key={org.id}
                      className="px-3 py-2 rounded-bravo border border-accent/40 bg-accent/10 flex items-center justify-between gap-2"
                    >
                      <div className="min-w-0">
                        <p className="truncate font-medium text-sm text-contrast">
                          {org.name}
                        </p>
                        <p className="text-xs text-text/70 capitalize">
                          Invited · {org.role || "member"}
                        </p>
                      </div>
                      <div className="flex items-center gap-1.5 shrink-0">
                        <Button
                          type="button"
                          onClick={async () => {
                            await onAcceptInvite?.(org.id);
                            onClose();
                          }}
                          className="px-2.5 py-1 text-xs rounded-alpha bg-contrast text-foreground font-semibold"
                        >
                          Join
                        </Button>
                        <Button
                          type="button"
                          onClick={() => onDeclineInvite?.(org.id)}
                          className="px-2 py-1 text-xs rounded-alpha border border-highlight hover:bg-highlight"
                        >
                          Decline
                        </Button>
                      </div>
                    </li>
                  );
                }

                return (
                  <li key={org.id}>
                    <button
                      type="button"
                      onClick={() => {
                        onSelect(org);
                        onClose();
                      }}
                      className={`w-full text-left px-3 py-2 rounded-bravo border cursor-pointer flex items-center justify-between ${
                        active
                          ? "bg-background border-contrast text-contrast"
                          : "bg-element/40 border-highlight hover:bg-highlight"
                      }`}
                    >
                      <span className="truncate font-medium">{org.name}</span>
                      <span className="text-xs text-text/60">{org.slug}</span>
                    </button>
                  </li>
                );
              })}
              {(!organizations || organizations.length === 0) && (
                <li className="text-sm text-text/60 py-2">No organizations yet.</li>
              )}
            </ul>
          )}

          <PrimaryButton type="button" onClick={openForm} className="w-full">
            + New organization
          </PrimaryButton>
        </div>
      )}
    </Modal>
  );
}
