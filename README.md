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

## Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+
- Docker (for PostgreSQL)

### Setup

1. Start the database:
   ```bash
   docker compose up -d
   ```

2. Start the backend:
   ```bash
   cd backend
   cp .env.example .env
   source .env
   go run ./cmd/api
   ```

3. Start the frontend:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

4. Open http://localhost:5173 and log in with the admin credentials from `.env`.
