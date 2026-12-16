import { useEffect, useState } from "react";
import { getCurrentUser, updateCurrentUser } from "@/features/account/api";
import Avatar from "@/components/ui/avatar";
import Button, { PrimaryButton } from "@/components/ui/button";
import PowerInput from "@/components/ui/input";
import ErrorMessage from "@/components/ui/error-message";
import SignOutIcon from "@/components/ui/icons/sign-out";

export default function SidebarProfile({ onSignOut }) {
  const [user, setUser] = useState(null);
  const [editing, setEditing] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [form, setForm] = useState({
    first_name: "",
    last_name: "",
    display_name: "",
  });

  useEffect(() => {
    let active = true;
    getCurrentUser()
      .then((data) => {
        if (!active || !data) return;
        setUser(data);
        setForm({
          first_name: data.first_name || "",
          last_name: data.last_name || "",
          display_name: data.display_name || "",
        });
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, []);

  const fullName =
    user?.display_name ||
    [user?.first_name, user?.last_name].filter(Boolean).join(" ") ||
    user?.email ||
    "Account";

  const handleSave = async (e) => {
    e.preventDefault();
    setSaving(true);
    setError("");
    try {
      const updated = await updateCurrentUser(form);
      setUser(updated);
      setEditing(false);
    } catch (err) {
      setError(err.message || "Failed to update profile");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="mt-auto pt-4 border-t border-highlight space-y-3">
      <div className="flex items-center gap-2.5">
        <Avatar src={user?.avatar_url} name={fullName} size={34} />
        <button
          type="button"
          onClick={() => {
            setError("");
            setEditing((prev) => !prev);
          }}
          className="min-w-0 flex-1 text-left cursor-pointer group"
        >
          <p className="truncate text-sm font-medium text-contrast group-hover:underline">
            {fullName}
          </p>
          {user?.email && (
            <p className="truncate text-xs text-text/60">{user.email}</p>
          )}
        </button>
        <Button
          onClick={onSignOut}
          ariaLabel="Sign out"
          className="hover:bg-highlight rounded-bravo shrink-0"
        >
          <SignOutIcon size={16} />
        </Button>
      </div>

      {editing && (
        <form onSubmit={handleSave} className="space-y-2.5 pt-1">
          <ErrorMessage message={error} />
          <PowerInput
            id="profile-first-name"
            label="First name"
            value={form.first_name}
            onChange={(val) => setForm((f) => ({ ...f, first_name: val }))}
            disabled={saving}
          />
          <PowerInput
            id="profile-last-name"
            label="Last name"
            value={form.last_name}
            onChange={(val) => setForm((f) => ({ ...f, last_name: val }))}
            disabled={saving}
          />
          <PowerInput
            id="profile-display-name"
            label="Display name"
            value={form.display_name}
            onChange={(val) => setForm((f) => ({ ...f, display_name: val }))}
            disabled={saving}
          />
          <div className="flex items-center justify-end gap-2 pt-1">
            <Button
              onClick={() => setEditing(false)}
              disabled={saving}
              className="text-xs px-2.5 py-1.5 rounded-alpha border border-highlight hover:bg-highlight"
            >
              Cancel
            </Button>
            <PrimaryButton type="submit" disabled={saving} className="text-xs py-1.5 px-3">
              {saving ? "Saving..." : "Save"}
            </PrimaryButton>
          </div>
        </form>
      )}
    </div>
  );
}
