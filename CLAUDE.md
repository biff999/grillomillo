# Grillomillo

Members-only webapp for a friend group.

## Tech Stack

- **Frontend:** Vue 3 + TypeScript + Vite (in `frontend/`)
- **Backend:** Go with stdlib router (in `backend/`)
- **Database:** PostgreSQL
- **Reverse Proxy:** Caddy (auto HTTPS)

## Project Rules

### Frontend

- **Mobile first.** All styles start from the smallest screen and scale up with `min-width` media queries.
- **Use design tokens.** All colors, spacing, typography, radii, and shadows come from CSS custom properties in `frontend/src/assets/tokens.css`. Never hardcode values that exist as tokens.
- **Responsive breakpoints** are defined as tokens in `tokens.css`. Use them consistently.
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
