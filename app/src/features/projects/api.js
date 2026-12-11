import { json, send } from "@/platform/api/client";

export function listProjects(orgId) {
  return send(`/api/v1/organizations/${orgId}/projects`);
}

export function createProject(orgId, input) {
  return send(`/api/v1/organizations/${orgId}/projects`, json("POST", input));
}

export function getProject(orgId, projectId) {
  return send(`/api/v1/organizations/${orgId}/projects/${projectId}`);
}

export function updateProject(orgId, projectId, input) {
  return send(`/api/v1/organizations/${orgId}/projects/${projectId}`, json("PUT", input));
}

export function deleteProject(orgId, projectId) {
  return send(`/api/v1/organizations/${orgId}/projects/${projectId}`, {
    method: "DELETE",
  });
}
