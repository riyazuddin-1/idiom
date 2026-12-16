import apiFetch, { json, send } from "@/platform/api/client";
import { clearAccessToken, isMockAuthEnabled } from "@/platform/api/auth";
import { AUTH_BASE } from "@/platform/config/env";

let mockProfile = {
  id: "uid_mock",
  email: "dev@idiom.local",
  first_name: "Dev",
  last_name: "User",
  display_name: "Dev User",
  avatar_url: "",
};

export async function getCurrentUser() {
  if (isMockAuthEnabled()) {
    return { ...mockProfile };
  }
  return send(`${AUTH_BASE}/me`);
}

export async function updateCurrentUser(payload) {
  if (isMockAuthEnabled()) {
    mockProfile = { ...mockProfile, ...payload };
    return { ...mockProfile };
  }
  return send(`${AUTH_BASE}/me`, json("PUT", payload));
}

export async function logout() {
  if (!isMockAuthEnabled()) {
    try {
      await apiFetch(`${AUTH_BASE}/logout`, { method: "POST" });
    } catch {
      // Clear local session even if remote revoke fails
    }
  }
  clearAccessToken();
}
