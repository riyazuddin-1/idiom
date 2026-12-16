import { useState } from "react";
import { useOutletContext } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import {
  deleteOrganizationMember,
  updateOrganizationMemberStatus,
} from "@/features/console/api";
import Button from "@/components/ui/button";
import { Dialog } from "@/components/ui/modal";
import ErrorMessage from "@/components/ui/error-message";
import Spinner from "@/components/ui/spinner";

export default function MembersPage() {
  const { organization } = useOutletContext();
  const {
    data: members,
    loading,
    error,
    refetch,
  } = useFetch(
    organization ? `/api/v1/organizations/${organization.id}/members` : null,
  );

  const [actionError, setActionError] = useState("");
  const [busyId, setBusyId] = useState(null);
  const [confirmMember, setConfirmMember] = useState(null);

  if (!organization) {
    return (
      <p className="text-sm text-text/70">Select an organization to view members.</p>
    );
  }

  const handleToggleStatus = async (member) => {
    const nextStatus = member.status === "active" ? "inactive" : "active";
    setBusyId(member.identity_id);
    setActionError("");
    try {
      await updateOrganizationMemberStatus(
        organization.id,
        member.identity_id,
        nextStatus,
      );
      refetch();
    } catch (err) {
      setActionError(err.message || "Failed to update member status");
    } finally {
      setBusyId(null);
    }
  };

  const handleDelete = async () => {
    if (!confirmMember) return;
    setBusyId(confirmMember.identity_id);
    setActionError("");
    try {
      await deleteOrganizationMember(organization.id, confirmMember.identity_id);
      setConfirmMember(null);
      refetch();
    } catch (err) {
      setActionError(err.message || "Failed to remove member");
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-contrast">Members</h1>
        <p className="text-sm text-text/70 mt-1">
          Manage member access and status for {organization.name}.
        </p>
      </div>

      <ErrorMessage message={actionError || error} />

      {loading ? (
        <Spinner label="Loading members" />
      ) : !members || members.length === 0 ? (
        <div className="p-6 rounded-bravo border border-highlight bg-foreground text-sm text-text/70">
          No members found.
        </div>
      ) : (
        <div className="rounded-bravo border border-highlight bg-foreground divide-y divide-highlight">
          {members.map((member) => {
            const busy = busyId === member.identity_id;
            const active = member.status === "active";

            return (
              <div
                key={member.identity_id}
                className="p-4 flex flex-wrap items-center justify-between gap-4"
              >
                <div className="min-w-0 space-y-1">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="font-mono text-sm text-contrast">
                      {member.identity_id}
                    </span>
                    <span className="text-xs px-2 py-0.5 rounded-alpha border border-highlight bg-background text-text capitalize">
                      {member.role}
                    </span>
                    <span
                      className={`text-xs px-2 py-0.5 rounded-alpha border ${
                        active
                          ? "border-accent/40 text-accent bg-accent/10"
                          : "border-highlight text-text/60 bg-background"
                      }`}
                    >
                      {member.status}
                    </span>
                  </div>
                  {member.joined_at && (
                    <p className="text-xs text-text/60">
                      Joined {new Date(member.joined_at).toLocaleDateString()}
                    </p>
                  )}
                </div>

                <div className="flex items-center gap-2">
                  <Button
                    onClick={() => handleToggleStatus(member)}
                    disabled={busy}
                    className="px-3 py-1.5 text-xs rounded-alpha border border-highlight hover:bg-highlight"
                  >
                    {active ? "Deactivate" : "Activate"}
                  </Button>
                  <Button
                    onClick={() => setConfirmMember(member)}
                    disabled={busy}
                    className="px-3 py-1.5 text-xs rounded-alpha border border-danger/40 text-danger hover:bg-danger/10"
                  >
                    Remove
                  </Button>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {confirmMember && (
        <Dialog
          title="Remove member"
          description={`Remove ${confirmMember.identity_id} from ${organization.name}?`}
          actionLabel="Remove"
          loading={busyId === confirmMember.identity_id}
          onAction={handleDelete}
          onClose={() => setConfirmMember(null)}
          actionClassName="bg-danger-action text-contrast hover:opacity-90"
        />
      )}
    </div>
  );
}
