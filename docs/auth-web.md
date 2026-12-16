# Auth Web UI — Go Templates & Static Assets

The `idiom-identity` service serves server-rendered auth pages (`login`, `register`, `forgot-password`, `password-reset`) directly from Go `html/template` without a Node.js build step.

## Structure

```text
api-services/web/auth/
├── handlers/
│   └── handlers.go                 # Template rendering + dict helper
├── routes/
│   └── routes.go                   # Page routes + /_auth/static/ file server
├── static/
│   ├── auth.css                    # Design tokens (mirrored from app/src/globals.css)
│   └── auth.js                     # Delegated password-toggle & status helper
└── templates/
    ├── base.html                   # Shared HTML shell
    ├── partials/
    │   └── power-input.html        # Reusable input partial (PowerInput parity)
    ├── login.html
    ├── register.html
    ├── forgot-password.html
    └── password-reset.html
```

---

## Routes

| Route | Handler / Asset | Purpose |
| --- | --- | --- |
| `GET /{project_id}/login` | `handlers.LoginPage` | Sign-in form |
| `GET /{project_id}/register` | `handlers.RegisterPage` | Registration form |
| `GET /{project_id}/forgot-password` | `handlers.ForgotPasswordPage` | Password reset request |
| `GET /{project_id}/password-reset` | `handlers.PasswordResetPage` | Set new password (`?scope=...`) |
| `GET /_auth/static/*` | `http.FileServer("web/auth/static")` | Serves `auth.css` and `auth.js` |

---

## Critical Points

### 1. `/_auth/static/` is required at runtime

`templates/base.html` loads:

- `/_auth/static/auth.css`
- `/_auth/static/auth.js`

Do **not** remove the `/_auth/static/` mount in `web/auth/routes/routes.go`. Without it, auth pages render unstyled and password visibility toggles stop working.

### 2. Go `ServeMux` static prefix rule

In Go 1.22+, `/{project_id}/login` matches any 2-segment path ending in `/login`.

- A 1-segment subtree like `/_auth/` **panics at startup** because it conflicts with `/{project_id}/login` (both match `/_auth/login`, and neither is more specific).
- Using a 2-segment literal prefix (`/_auth/static/`) only matches paths with 3+ segments, avoiding any conflict with `/{project_id}/...` routes.

### 3. Working directory must be `api-services/`

`handlers.go` (`web/auth/templates/...`) and `routes.go` (`http.Dir("web/auth/static")`) use paths relative to `api-services/`.

- **Local dev:** run `go run ./cmd/auth` from `api-services/`.
- **Production (Render):** `idiom-identity` must keep `Root Directory = api-services` so `./app` starts with `api-services/` as its working directory.

---

## `power-input` Partial & Design Parity

`templates/partials/power-input.html` mirrors `app/src/components/ui/input.jsx`:

- Renders a compact label with `*` when `Required` is `true`.
- Wraps `<input>` inside `.power-input-box` using `:focus-within` so inline controls stay inside the input border.
- Automatically renders the eye-toggle button (`data-password-toggle`) when `Type` is `"password"`; `static/auth.js` handles toggling `password` ↔ `text` and updating `aria-label` / `aria-pressed`.
- `static/auth.css` mirrors the console color tokens from `app/src/globals.css` (dark-first with `prefers-color-scheme: light` support).

Usage inside a page template:

```html
{{template "power-input" (dict
    "Label" "Password"
    "Type" "password"
    "ID" "password"
    "Name" "password"
    "Placeholder" "Password"
    "Autocomplete" "current-password"
    "Required" true
)}}
```

Optional keys: `Disabled`, `AutoFocus`, `ErrorID` (renders a `.field-error` span below the input).
