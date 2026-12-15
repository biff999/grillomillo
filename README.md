# Grillomillo

Members-only webapp for our friend group.

## Features

- Calendar for events and meetups
- Gallery with links to Google Photos albums
- Interactive voting for tastings
- Friendship rules page
- Invite-only member management

## Tech Stack

- **Frontend:** Vue 3 + TypeScript + Vite
- **Backend:** Go (stdlib router)
- **Database:** PostgreSQL
- **Reverse Proxy:** Caddy (auto HTTPS)

---

## Local Development

### Prerequisites

- Go 1.21+
- Node.js 18+
- Docker & Docker Compose

### 1. Start the database

```bash
docker compose up -d
```

This starts PostgreSQL on `localhost:5432` with the default dev credentials.

### 2. Start the backend

```bash
cd backend
cp .env.example .env    # only needed the first time
source .env
go run ./cmd/api
```

The API runs on `http://localhost:8080`. On first start it creates the database tables and seeds an admin user with the credentials from `.env`.

> **Hinweis:** `go run` does not hot-reload. After making backend code changes, stop the running process (`Ctrl+C`) and run `go run ./cmd/api` again.

### 3. Start the frontend

```bash
cd frontend
npm install              # only needed the first time
npm run dev
```

The frontend runs on `http://localhost:5173` and proxies API calls to `:8080`.

### 4. Log in

Open `http://localhost:5173` and log in with the admin email/password from `backend/.env` (defaults: `admin@grillomillo.local` / `changeme123`).

---

## Deploying to a VPS

This guide assumes a fresh Ubuntu/Debian VPS (e.g. Hetzner Cloud) with a domain pointing to it.

### Prerequisites on the server

```bash
# Install Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
# Log out and back in, then verify:
docker --version

# Install Docker Compose plugin (if not included)
sudo apt install docker-compose-plugin

# Install Git
sudo apt install git
```

### 1. Clone the repo

```bash
git clone https://github.com/biff999/grillomillo.git
cd grillomillo
```

### 2. Configure environment

```bash
cp .env.prod.example .env
```

Edit `.env` and set **all** values:

| Variable | Description |
|---|---|
| `POSTGRES_PASSWORD` | Strong random password for the database |
| `JWT_SECRET` | Long random string for signing auth tokens (e.g. `openssl rand -hex 32`) |
| `ADMIN_EMAIL` | Email for the initial admin account |
| `ADMIN_PASSWORD` | Password for the initial admin account |
| `BASE_URL` | Your domain with https, e.g. `https://grillomillo.de` |
| `SMTP_HOST` | SMTP server hostname (e.g. `smtp.webgo.de`) |
| `SMTP_PORT` | SMTP port, usually `587` |
| `SMTP_USER` | SMTP login (e.g. `noreply@grillomillo.de`) |
| `SMTP_PASSWORD` | SMTP password |
| `SMTP_FROM` | Sender address for invite emails |
| `VITE_API_URL` | Public API URL, e.g. `https://grillomillo.de/api` |

### 3. Point your domain

Add a DNS A record for `grillomillo.de` pointing to your VPS IP. Caddy handles HTTPS certificates automatically via Let's Encrypt.

If your domain differs from `grillomillo.de`, update the `Caddyfile` accordingly.

### 4. Deploy

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

This builds and starts all four services:

| Service | Role |
|---|---|
| `db` | PostgreSQL database |
| `backend` | Go API server |
| `frontend` | Vue app served by nginx |
| `caddy` | Reverse proxy with auto HTTPS |

The app will be available at `https://grillomillo.de` once DNS propagates and Caddy obtains the certificate.

### 5. Verify

```bash
# Check all containers are running
docker compose -f docker-compose.prod.yml ps

# View backend logs
docker compose -f docker-compose.prod.yml logs backend

# View caddy logs (for certificate issues)
docker compose -f docker-compose.prod.yml logs caddy
```

### Updating

```bash
cd grillomillo
git pull
docker compose -f docker-compose.prod.yml up -d --build
```

The database volume persists across rebuilds. Only the backend and frontend containers are rebuilt.

### Backups

Back up the PostgreSQL data:

```bash
docker compose -f docker-compose.prod.yml exec db \
  pg_dump -U grillomillo grillomillo > backup_$(date +%Y%m%d).sql
```

Restore from a backup:

```bash
cat backup_20261215.sql | docker compose -f docker-compose.prod.yml exec -T db \
  psql -U grillomillo grillomillo
```
