import { useState } from "react";
import { useOutletContext } from "react-router-dom";
import useFetch from "@/platform/hooks/useFetch";
import {
  deleteOrganizationMember,
  inviteOrganizationMember,
  updateOrganizationMemberStatus,
} from "@/features/console/api";
import Button, { PrimaryButton } from "@/components/ui/button";
import PowerInput from "@/components/ui/input";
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

  const [email, setEmail] = useState("");
  const [role, setRole] = useState("member");
  const [inviting, setInviting] = useState(false);
  const [inviteMessage, setInviteMessage] = useState("");
  const [actionError, setActionError] = useState("");
  const [busyId, setBusyId] = useState(null);
  const [confirmMember, setConfirmMember] = useState(null);

  if (!organization) {
    return (
      <p className="text-sm text-text/70">Select an organization to view members.</p>
    );
  }

  const handleInvite = async (e) => {
    e.preventDefault();
    setInviting(true);
    setActionError("");
    setInviteMessage("");
    try {
      await inviteOrganizationMember(organization.id, { email, role });
      setEmail("");
      setRole("member");
      setInviteMessage("Invitation sent.");
      refetch();
    } catch (err) {
      setActionError(err.message || "Failed to send invitation");
    } finally {
      setInviting(false);
    }
  };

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
          Invite users and manage member access for {organization.name}.
        </p>
      </div>

      <form
        onSubmit={handleInvite}
        className="p-4 rounded-bravo border border-highlight bg-foreground flex flex-wrap items-end gap-3"
      >
        <div className="flex-1 min-w-52">
          <PowerInput
            id="invite-email"
            type="email"
            label="Invite by email"
            placeholder="user@example.com"
            value={email}
            onChange={setEmail}
            required
            disabled={inviting}
          />
        </div>
        <div className="w-36">
          <label htmlFor="invite-role" className="block text-xs font-medium mb-1">
            Role
          </label>
          <select
            id="invite-role"
            value={role}
            onChange={(e) => setRole(e.target.value)}
            disabled={inviting}
            className="w-full p-2 text-base bg-background text-text rounded-lg border border-highlight outline-none focus:border-contrast"
          >
            <option value="member">Member</option>
            <option value="admin">Admin</option>
          </select>
        </div>
        <PrimaryButton type="submit" disabled={inviting}>
          {inviting ? "Inviting..." : "Send invite"}
        </PrimaryButton>
      </form>

      <ErrorMessage message={actionError || error?.message} />
      {inviteMessage && (
        <p className="rounded-bravo border border-accent/40 bg-accent/10 p-2 text-sm text-accent">
          {inviteMessage}
        </p>
      )}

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
            const invited = member.status === "invited";

            return (
              <div
                key={member.identity_id}
                className="p-4 flex flex-wrap items-center justify-between gap-4"
              >
                <div className="min-w-0 space-y-1">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="text-sm font-medium text-contrast">
                      {member.display_name || member.email || member.identity_id}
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
                  <p className="text-xs text-text/60">
                    {member.email ? `${member.email} · ` : ""}
                    <span className="font-mono">{member.identity_id}</span>
                    {member.joined_at &&
                      ` · ${invited ? "Invited" : "Joined"} ${new Date(member.joined_at).toLocaleDateString()}`}
                  </p>
                </div>

                <div className="flex items-center gap-2">
                  {!invited && (
                    <Button
                      onClick={() => handleToggleStatus(member)}
                      disabled={busy}
                      className="px-3 py-1.5 text-xs rounded-alpha border border-highlight hover:bg-highlight"
                    >
                      {active ? "Deactivate" : "Activate"}
                    </Button>
                  )}
                  <Button
                    onClick={() => setConfirmMember(member)}
                    disabled={busy}
                    className="px-3 py-1.5 text-xs rounded-alpha border border-danger/40 text-danger hover:bg-danger/10"
                  >
                    {invited ? "Cancel invite" : "Remove"}
                  </Button>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {confirmMember && (
        <Dialog
          title={confirmMember.status === "invited" ? "Cancel invitation" : "Remove member"}
          description={`Remove ${confirmMember.display_name || confirmMember.email || confirmMember.identity_id} from ${organization.name}?`}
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
