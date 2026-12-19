import { AUTH_BASE } from "@/platform/config/env";

const ACCESS_TOKEN_KEY = "idiom_access_token";

let accessToken = sessionStorage.getItem(ACCESS_TOKEN_KEY);

export function isAuthenticated() {
  return !!getAccessToken();
}

export function getAccessToken() {
  return accessToken;
}

export function setAccessToken(token) {
  accessToken = token;

  if (token) {
    sessionStorage.setItem(ACCESS_TOKEN_KEY, token);
  } else {
    sessionStorage.removeItem(ACCESS_TOKEN_KEY);
  }
}

export function clearAccessToken() {
  setAccessToken(null);
}

export async function authenticate(code) {
  const response = await fetch(`${AUTH_BASE}/session/token`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Project-ID": "idiom" },
    body: JSON.stringify({ code }),
    credentials: "include",
  });

  if (!response.ok) {
    throw new Error("Failed to authenticate");
  }

  const { data } = await response.json();
  setAccessToken(data.accessToken);
  return accessToken;
}

export async function reAuthenticate() {
  const response = await fetch(`${AUTH_BASE}/token`, {
    method: "POST",
    headers: { "X-Project-ID": "idiom" },
    credentials: "include",
  });

  if (!response.ok) {
    clearAccessToken();
    throw new Error("Re-authentication failed");
  }

  const { data } = await response.json();
  setAccessToken(data.accessToken);
  return data.accessToken;
}
