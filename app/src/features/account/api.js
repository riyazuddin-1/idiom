import apiFetch, { json, send } from "@/platform/api/client";
import { clearAccessToken } from "@/platform/api/auth";
import { AUTH_BASE } from "@/platform/config/env";

export async function getCurrentUser() {
  return send(`${AUTH_BASE}/me`);
}

export async function updateCurrentUser(payload) {
  return send(`${AUTH_BASE}/me`, json("PUT", payload));
}

export async function logout() {
  try {
    await apiFetch(`${AUTH_BASE}/logout`, { method: "POST" });
  } catch {
    // Clear local session even if remote revoke fails
  }
  clearAccessToken();
}
