import { clearAccessToken, getAccessToken, isMockAuthEnabled, reAuthenticate } from "./auth";
import { mockApiFetch } from "./mock";

export async function envelope(url, options) {
  const response = await apiFetch(url, options);
  const result = await response.json();

  if (!result.success) {
    throw new Error(result.message || "Request failed");
  }

  return result;
}

export async function send(url, options) {
  const result = await envelope(url, options);
  return result.data;
}

export function json(method, body) {
  return {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
}

export default async function apiFetch(url, options = {}, requireAuth = true) {
  if (isMockAuthEnabled() && typeof url === "string" && url.startsWith("/api/v1/")) {
    return mockApiFetch(url, options);
  }

  const token = getAccessToken();

  const request = (accessToken) =>
    fetch(url, {
      ...options,
      credentials: "include",
      headers: {
        ...options.headers,
        ...(requireAuth && accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
      },
    });

  let response = await request(token);

  if (response.status === 401 && requireAuth) {
    try {
      const newToken = await reAuthenticate();
      response = await request(newToken);
    } catch {
      clearAccessToken();
    }
  }

  return response;
}
