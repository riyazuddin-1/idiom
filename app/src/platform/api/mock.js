const STORAGE_KEY = "idiom_mock_data";

const defaultData = {
  organizations: [
    {
      id: "org-1",
      name: "Northstar Studio",
      slug: "northstar-studio",
      status: "active",
      createdAt: "2025-03-01T09:00:00.000Z",
    },
    {
      id: "org-2",
      name: "Launchpad Labs",
      slug: "launchpad-labs",
      status: "active",
      createdAt: "2025-04-11T15:30:00.000Z",
    },
  ],
  projects: {
    "org-1": [
      {
        id: "prj_1a0180b99de",
        org_id: "org-1",
        name: "notelet",
        slug: "notelet",
        description: "",
        status: "active",
        auth_options: ["email"],
        redirect_urls: [
          {
            device: "web",
            url: "https://notelet-backend.vercel.app/auth/callback",
          },
          {
            device: "mobile",
            url: "https://notelet-backend.vercel.app/auth/callback",
          },
        ],
        allowed_origins: [],
        created_at: "2026-08-19T03:23:29.525282Z",
        updated_at: "2026-08-19T03:23:29.525282Z",
      },
      {
        id: "proj-admin",
        org_id: "org-1",
        name: "Admin Portal",
        slug: "admin-portal",
        description: "",
        status: "active",
        auth_options: ["email"],
        redirect_urls: [],
        allowed_origins: [],
        createdAt: "2025-03-15T11:00:00.000Z",
      },
    ],
    "org-2": [
      {
        id: "proj-mobile",
        org_id: "org-2",
        name: "Mobile App",
        slug: "mobile-app",
        description: "",
        status: "active",
        auth_options: ["email"],
        redirect_urls: [],
        allowed_origins: [],
        createdAt: "2025-04-18T09:00:00.000Z",
      },
    ],
  },
};

function loadData() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) return JSON.parse(raw);
  } catch {
    // ignore storage errors
  }
  return structuredClone(defaultData);
}

function saveData(data) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(data));
  } catch {
    // ignore storage errors
  }
}

function mockJsonResponse(data, status = 200) {
  return new Response(JSON.stringify({ success: true, data }), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

export function mockApiFetch(url, options = {}) {
  const method = (options.method || "GET").toUpperCase();
  const path = String(url || "");
  const store = loadData();

  if (path === "/api/v1/organizations" && method === "GET") {
    return mockJsonResponse(store.organizations);
  }

  if (path === "/api/v1/organizations" && method === "POST") {
    const body = JSON.parse(options.body || "{}");
    const org = {
      id: `org-${Date.now()}`,
      name: body.name || "Untitled",
      slug: body.slug || String(body.name || "untitled").toLowerCase().replace(/\s+/g, "-"),
      status: "active",
      createdAt: new Date().toISOString(),
    };
    store.organizations.push(org);
    store.projects[org.id] = [];
    saveData(store);
    return mockJsonResponse(org, 201);
  }

  const projectsMatch = path.match(/^\/api\/v1\/organizations\/([^/]+)\/projects$/);
  if (projectsMatch && method === "GET") {
    return mockJsonResponse(store.projects[projectsMatch[1]] || []);
  }

  if (projectsMatch && method === "POST") {
    const orgId = projectsMatch[1];
    const body = JSON.parse(options.body || "{}");
    const project = {
      id: `prj_${Date.now()}`,
      org_id: orgId,
      name: body.name || "Untitled",
      slug: body.slug || String(body.name || "untitled").toLowerCase().replace(/\s+/g, "-"),
      description: body.description || "",
      status: "active",
      auth_options: ["email"],
      redirect_urls: body.redirect_urls || [],
      allowed_origins: body.allowed_origins || [],
      createdAt: new Date().toISOString(),
    };
    store.projects[orgId] = [...(store.projects[orgId] || []), project];
    saveData(store);
    return mockJsonResponse(project, 201);
  }

  const projectMatch = path.match(
    /^\/api\/v1\/organizations\/([^/]+)\/projects\/([^/]+)$/,
  );
  if (projectMatch && method === "GET") {
    const [, orgId, projectId] = projectMatch;
    const project = (store.projects[orgId] || []).find((p) => p.id === projectId);
    if (!project) return mockJsonResponse({ message: "Project not found" }, 404);
    return mockJsonResponse(project);
  }

  if (projectMatch && method === "PUT") {
    const [, orgId, projectId] = projectMatch;
    const body = JSON.parse(options.body || "{}");
    const list = store.projects[orgId] || [];
    const index = list.findIndex((p) => p.id === projectId);
    if (index === -1) return mockJsonResponse({ message: "Project not found" }, 404);
    list[index] = { ...list[index], ...body, updated_at: new Date().toISOString() };
    saveData(store);
    return mockJsonResponse(list[index]);
  }

  return mockJsonResponse([], 404);
}
