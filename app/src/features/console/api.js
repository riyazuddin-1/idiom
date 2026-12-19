import apiFetch, { json, send } from "@/platform/api/client";

async function sendNoContent(url, options) {
  const response = await apiFetch(url, options);
  if (response.status === 204) return null;
  const result = await response.json().catch(() => ({}));
  if (!response.ok || result.success === false) {
    throw new Error(result.message || "Request failed");
  }
  return result.data ?? null;
}

export function listOrganizations() {
  return send("/api/v1/organizations");
}

export function getOrganization(orgId) {
  return send(`/api/v1/organizations/${orgId}`);
}

export function createOrganization(input) {
  return send("/api/v1/organizations", json("POST", input));
}

export function updateOrganization(orgId, input) {
  return send(`/api/v1/organizations/${orgId}`, json("PUT", input));
}

export function updateOrganizationStatus(orgId, status) {
  return send(`/api/v1/organizations/${orgId}/status`, json("PUT", { status }));
}

export function deleteOrganization(orgId) {
  return sendNoContent(`/api/v1/organizations/${orgId}`, { method: "DELETE" });
}

export function listOrganizationMembers(orgId) {
  return send(`/api/v1/organizations/${orgId}/members`);
}

export function updateOrganizationMemberStatus(orgId, identityId, status) {
  return send(
    `/api/v1/organizations/${orgId}/members/${identityId}/status`,
    json("PUT", { status }),
  );
}

export function deleteOrganizationMember(orgId, identityId) {
  return sendNoContent(`/api/v1/organizations/${orgId}/members/${identityId}`, {
    method: "DELETE",
  });
}

export function inviteOrganizationMember(orgId, input) {
  return send(`/api/v1/organizations/${orgId}/members/invite`, json("POST", input));
}

export function acceptOrganizationInvitation(orgId) {
  return send(`/api/v1/organizations/${orgId}/invitations/accept`, {
    method: "POST",
  });
}

export function declineOrganizationInvitation(orgId) {
  return sendNoContent(`/api/v1/organizations/${orgId}/invitations/decline`, {
    method: "POST",
  });
}
