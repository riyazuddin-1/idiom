# Local Development Setup & Working Logic

This guide covers running Idiom locally with PostgreSQL, the two Go services (`cmd/auth` and `cmd/console`), and the React console (`app`).

---

## 1. Database Setup

Run the SQL migrations in `api-services/migrations/` against your local PostgreSQL database:

1. [`0001_initial_schema.sql`](../api-services/migrations/0001_initial_schema.sql) — creates `organizations`, `projects`, `identities`, `org_members`, and `sessions` with foreign keys and minimal indexes.
2. [`0002_seed_idiom_project.sql`](../api-services/migrations/0002_seed_idiom_project.sql) — seeds `org_idiom` and the `idiom` project with local redirect URLs (`http://localhost:5173/callback`, `http://localhost:8081/callback`) and allowed origins (`http://localhost:5173`, `http://localhost:8081`).

```bash
psql "$POSTGRES_DSN" -f api-services/migrations/0001_initial_schema.sql
psql "$POSTGRES_DSN" -f api-services/migrations/0002_seed_idiom_project.sql
```

---

## 2. Environment Files

Copy the example env files and fill in your local values (`POSTGRES_DSN`, `JWT_PRIVATE_KEY`, `JWT_PUBLIC_KEY`, `VERIFICATION_SECRET`):

- [`api-services/.env.example`](../api-services/.env.example) → `api-services/.env`
- [`app/.env.example`](../app/.env.example) → `app/.env`

Default local ports and origins:

| Service | Port | Notes |
| --- | --- | --- |
| Auth service (`cmd/auth`) | `8080` | `AUTH_BASE_URL=http://localhost:8080`, `ALLOWED_ORIGINS=http://localhost:5173,http://localhost:8081` |
| Console service (`cmd/console`) | `8081` | Serves `/api/v1/*` (and `app/dist` in production) |
| React Vite dev server (`app`) | `5173` | Proxies `/api/*` → `http://localhost:8081` |

---

## 3. Running Locally

Start each process in its own terminal:

```bash
# Terminal 1 — Auth service (port 8080)
cd api-services
go run ./cmd/auth

# Terminal 2 — Console service (port 8081)
cd api-services
go run ./cmd/console

# Terminal 3 — React Console (port 5173)
cd app
npm run dev
```

Open `http://localhost:5173`.

> **Working directory rule:** Run `go run ./cmd/auth` from `api-services/` so template and static asset paths (`web/auth/templates/...`, `web/auth/static/`) resolve properly. See [auth-web.md](./auth-web.md).

---

## 4. Working Logic

### Authentication & Redirect Flow
1. Unauthenticated users on `http://localhost:5173` are sent to `http://localhost:8080/idiom/login` (`AUTH_LOGIN_URL` in `app/src/platform/config/env.js`).
2. After login on `cmd/auth`, the server creates a session in `sessions`, issues a short-lived encrypted `code`, and redirects to `http://localhost:5173/callback?code=...` (matched against `projects.redirect_urls`).
3. `Callback` calls `POST http://localhost:8080/api/v1/session/token` with `X-Project-ID: idiom` and `credentials: "include"`. `cmd/auth` sets the `HttpOnly` refresh cookie and returns an RS256 access JWT, which the console stores in `sessionStorage` and refreshes automatically via `POST /api/v1/token` on `401`.
4. Profile reads/updates use `GET` / `PUT http://localhost:8080/api/v1/me`; sign-out calls `POST http://localhost:8080/api/v1/logout` and clears `sessionStorage`.

### Organization Access, Invitations & Joining
1. **Listing (`GET /api/v1/organizations`)**: Returns all organizations where the user's `org_members.status` is `active` or `invited`, including `membership_status` and `role`.
2. **Access Gate (`AuthorizeOrg`)**: All organization, member, and project routes check `org_members` for `status = 'active'` and role rank (`member < admin < owner`). Invited users cannot access a workspace until they join.
3. **Inviting (`POST /api/v1/organizations/{oid}/members/invite`)**: Requires `admin` or `owner`. Looks up the invitee by email in `identities`, inserts/updates `org_members` with `status = 'invited'`, and sends an invitation email via `packages/email/sender.go` (`HTTPMailSender`).
4. **Joining / Declining**: In the console's organization switcher modal, `invited` organizations appear with **Join** (`POST /api/v1/organizations/{oid}/invitations/accept`, setting `status = 'active'`) and **Decline** (`POST /api/v1/organizations/{oid}/invitations/decline`, removing the invite).
