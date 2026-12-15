# Grillomillo

Members-only webapp for a friend group.

## Tech Stack

- **Frontend:** Vue 3 + TypeScript + Vite + Vuetify (MD3) + Tailwind CSS v4 (utilities only) (in `frontend/`)
- **Backend:** Go with stdlib router (in `backend/`)
- **Database:** PostgreSQL
- **Reverse Proxy:** Caddy (auto HTTPS)

## Project Rules

### Frontend

- **Material Design 3 via Vuetify.** Use Vuetify components (`v-btn`, `v-card`, `v-text-field`, etc.) instead of custom HTML+CSS. Follow MD3 design principles.
- **Mobile first.** Vuetify handles responsiveness, but always test mobile layouts first.
- **Tailwind is utilities-only** for things Vuetify has no prop/utility for (sizes, `whitespace-*`, `object-*`, …) instead of custom CSS or inline styles. `frontend/src/assets/main.css` sets the cascade layer order and skips Tailwind's preflight; it must stay the first import in `main.ts`. On class name collisions (`rounded-md`, `w-100`, …) Vuetify's definition wins.
- **Vuetify theme** is configured in `frontend/src/plugins/vuetify.ts`. Use theme colors, not hardcoded values.
- **Centralized API client.** All HTTP calls go through `frontend/src/api.ts`. Never create ad-hoc axios instances.
- **Auth store** lives in `frontend/src/stores/auth.ts`. Use `useAuthStore()` for auth state.
- **Logo** is at `frontend/src/assets/logo.svg`. Import it as a URL (`import logoUrl from '@/assets/logo.svg'`).
- **German language.** All user-facing text in the frontend and emails is in German.

### Backend

- Standard Go project layout: `cmd/api/` for the entry point, `internal/` for packages.
- Database migrations run automatically on startup in `internal/db/migrate.go`.
- Admin user is seeded on first start if no admin exists.
- Environment config via env vars (see `backend/.env.example`).

### General

- Keep it simple. This is a small app for a friend group, not enterprise software.
- Commit messages: imperative mood, short summary line, optional body explaining why.
