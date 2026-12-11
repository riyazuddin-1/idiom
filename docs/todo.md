# Idiom Feature Completion Plan

This plan covers the four pending areas:
1. **Profile Management** (Auth `/me` API + Console sidebar profile)
2. **Organization Management** (Settings + Members)
3. **Organization Overview** (Rich workspace dashboard)
4. **API Keys Flow** (Whether it is needed and how to design it cleanly)

> [!IMPORTANT]
> No code has been modified yet. Implementation will begin only after you approve and confirm whether to include **Section 4 (API Keys)** now or defer it.

---

## 1. Profile Management (Auth + Console)

### Current Gap
- `api/auth/handlers/handlers.go`: `GetCurrentUserHandler` (`GET /api/v1/me`) and `UpdateCurrentUserHandler` (`PUT /api/v1/me`) are empty stubs.
- `domains/identities/repository.go`: Only has `GetIdentityByEmail`, `VerifyIdentityEmail`, `UpdatePassword`, and `CreateIdentity` — no `GetByID` or `UpdateProfile`.
- `app/`: No profile UI or `GET/PUT /me` integration; sign-out only clears `sessionStorage` locally without calling `POST /api/v1/logout`.

### Planned Changes
1. **Backend (`api-services/`)**:
   - Add `ErrIdentityNotFound = errors.New("identity_not_found")` and `ErrInvalidProfile = errors.New("invalid_profile")` to `domains/identities`.
   - Add `GetByID(ctx, identityID)` and `UpdateProfile(ctx, identityID, UpdateProfileInput{FirstName, LastName, DisplayName})` to `domains/identities/repository.go` and `service.go`.
   - Add `ValidateUpdateProfile()` in `api/auth/middlewares/validation.go` using `packages/request.Body[T]`.
   - Implement `GetCurrentUserHandler` and `UpdateCurrentUserHandler` in `api/auth/handlers/handlers.go` (returning `identity` without `password_hash`).
2. **Frontend (`app/src/`)**:
   - Add `src/components/ui/avatar.jsx` (ported from Gallery's `avatar.tsx` in plain JS).
   - Add `src/features/account/api.js` (`getCurrentUser`, `updateCurrentUser`, `logout` against `AUTH_BASE` with `Authorization: Bearer <token>` and `credentials: "include"`).
   - Add `src/components/profile.jsx` (inspired by Gallery's `SidebarProfile` in `components/profile.tsx`) in the Console sidebar: displays avatar, full name/email, an inline/expandable editor for `first_name`, `last_name`, and `display_name`, and wires Sign Out to `POST /api/v1/logout`.

---

## 2. Organization Management

### Current Gap
- Backend already has `PUT /organizations/{oid}`, `PUT /organizations/{oid}/status`, `DELETE /organizations/{oid}`, and member routes (`GET /members`, `PUT /members/{uid}/status`, `DELETE /members/{uid}`), **but**:
  - `api/console/handlers/members.go` does not verify that the caller is an active `admin`/`owner` of `{oid}` before listing/updating/deleting members.
  - There is no `GET /organizations/{oid}` endpoint.
- Frontend only has an organization switcher/creator modal — no Organization Settings or Members UI.

### Planned Changes
1. **Backend (`api-services/api/console/`)**:
   - Add `AuthorizeOrg(minRole)` middleware in `api/console/middlewares/auth.go` (checking active membership in `organizations` for `{oid}` with role rank `member < admin < owner`) and attach it to org & member routes via `middleware.Chain`.
   - Add `GET /organizations/{oid}` (`GetOrganizationHandler`).
2. **Frontend (`app/src/features/console/`)**:
   - Add **Members** page (`pages/members.jsx`, route `/console/members`): list members with role/status badges, toggle status (`active`/`inactive`), and remove member with `Dialog` confirmation.
   - Add **Organization Settings** page (`pages/settings.jsx`, route `/console/settings`): edit organization `name` and `slug` (with auto-`slugify`), update status (`active`/`inactive`), and delete organization with `Dialog` confirmation.
   - Add `Members` and `Settings` links to the Console sidebar in `pages/layout.jsx`.

---

## 3. Proper Organization Overview (`/console`)

### Current Gap
- `features/console/pages/dashboard.jsx` only shows organization count and project count.

### Planned Changes
1. **Frontend (`app/src/features/console/pages/dashboard.jsx`)**:
   - Fetch organization projects and members in parallel (`useFetch`).
   - **Header**: Organization name, slug, status badge (`active`/`inactive`), created date, and quick link to Organization Settings.
   - **Metrics Grid**:
     - Projects (total + active count)
     - Members (total + active count)
     - Configured Redirect URLs (across projects)
   - **Recent Projects**: Top 5 projects with status, slug, redirect count, and direct links to `/console/projects/:projectId` + `+ New project` action.
   - **Integration Quick Reference**: Displays the Auth Base URL, JWKS endpoint (`/.well-known/jwks.json`), and project login URL pattern (`/{project_slug}/login`).

---

## 4. API Keys Flow — Analysis & Proposed Design

### Do You Need API Keys?
- **For frontend / browser / mobile login**: **No.** End-user authentication uses redirects (`/{project_id}/login` -> `code` -> `POST /api/v1/session/token` -> `HttpOnly` refresh cookie + short-lived RS256 JWT verified via `/.well-known/jwks.json`). Browser apps must never hold secret API keys.
- **For server-to-server / backend SDKs**: **Yes, if** you want customer backends to call Idiom directly (e.g., server-side user lookup/creation, revoking sessions, or confidential server-to-server token exchange). Note that `TokenRequest` in `api/auth/middlewares/validation.go` already includes an `APIKey` field.

### Recommended Architecture (If Enabled)
1. **Domain (`domains/api_keys`)**:
   - Fields: `id` (`key_...`), `project_id`, `name`, `key_prefix` (e.g., `idk_live_9f3a1c`), `key_hash` (SHA-256 of the full secret — never store plaintext), `scopes` (`[]string`, e.g., `identities:read`, `identities:write`, `sessions:revoke`), `status` (`active` / `revoked`), `last_used_at`, `expires_at`, `created_by`, `created_at`.
2. **One-Time Reveal & Rotation**:
   - `POST /api/v1/organizations/{oid}/projects/{pid}/api-keys`: Generates `idk_live_<32-byte-random>`, stores `key_prefix` + `key_hash`, and returns the plaintext key **once** in the response.
   - `POST .../api-keys/{kid}/rotate`: Issues a new secret and revokes the previous key.
   - `DELETE .../api-keys/{kid}`: Marks `status = "revoked"` (preserving audit trail).
3. **Auth Middleware (`AuthenticateAPIKey(scope)`)**:
   - Reads `Authorization: Bearer idk_...` (or `X-API-Key`), hashes the token, verifies active + non-expired + scope match, and injects `project_id` into request context.
4. **Console UI (`features/projects/components/api-keys.jsx`)**:
   - Embedded inside Project Detail: list keys by `name`, `key_prefix`, `scopes`, `status`, `last_used_at`; create modal with one-time copy warning; rotate and revoke confirmation dialogs.

### Recommendation
Implement **Sections 1, 2, and 3** first, and confirm whether you want **Section 4 (API Keys)** included in this pass or deferred until server-to-server auth endpoints are prioritized.
