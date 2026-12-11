import { json, send } from "@/platform/api/client";

export function listOrganizations() {
  return send("/api/v1/organizations");
}

export function createOrganization(input) {
  return send("/api/v1/organizations", json("POST", input));
}

export function updateOrganization(orgId, input) {
  return send(`/api/v1/organizations/${orgId}`, json("PUT", input));
}

export function deleteOrganization(orgId) {
  return send(`/api/v1/organizations/${orgId}`, { method: "DELETE" });
}
