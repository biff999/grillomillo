# Grillomillo

Members-only webapp for our friend group.

## Features

### Kalender
- Events erstellen mit Titel, Datum/Uhrzeit, Beschreibung und Ort
- RSVP-System (Zusage / Absage / Vielleicht)
- Automatische E-Mail-Erinnerungen 1 Woche vor dem Event
- iCal-Export (.ics) für externe Kalender-Apps
- Ganztägige Events

### Geburtstage
- Geburtstag im Profil hinterlegen
- Automatische Geburtstags-Events im Kalender für das aktuelle Jahr
- E-Mail-Benachrichtigung an alle Mitglieder am Geburtstag
- Jährliche Neugenerierung, Aufräumen am Jahresende

### Galerie
- Externe Foto-Alben verlinken (Google Photos etc.)
- Automatisches Laden von Titel und Thumbnail
- Lokales Thumbnail-Caching
- Tag-System zum Kategorisieren

### Tastings / Voting
- Blind-Tastings erstellen (Wein, Bier, Grillsaucen, ...)
- Artikel mit optionalem Preis hinzufügen
- Bewertung von 0–10 in 0,5er-Schritten
- Automatisches Ranking nach Durchschnittsbewertung
- Teilnehmer- und Artikelstatistiken
- Automatisches Abschließen nach 7 Tagen

### Satzung / Regeln
- Rich-Text-Editor (Tiptap) für gemeinsame Regeln
- Bearbeitbar durch Schreiberlinge und Admins

### Benachrichtigungen
- Erinnerungen für Events (1 Woche vorher)
- Benachrichtigung bei Geburtstagen
- Per E-Mail und/oder als Push-Benachrichtigung (Web Push, pro Gerät)
- Push auf iPhone/iPad nur in der installierten App (ab iOS 16.4, „Zum Home-Bildschirm“)
- Individuell ein-/ausschaltbar pro Mitglied

### Mitgliederverwaltung
- Einladungssystem per E-Mail
- Rollen: Mitglied, Schreiberling, Admin
- Rollenverwaltung durch Admins

### Konto & Sonstiges
- Profil bearbeiten (Name, Geburtstag)
- Passwort-Zurücksetzen per E-Mail
- Progressive Web App (PWA) mit Offline-Support
- Dark/Light Mode mit System-Erkennung
- Mobile-first Design (Vuetify / Material Design 3)

## Tech Stack

- **Frontend:** Vue 3 + TypeScript + Vite + Vuetify (MD3) + Tailwind CSS v4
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

> **Push notifications** need the service worker, which only exists in a production build. To try them locally, set the `VAPID_*` variables (`go run ./cmd/vapidkeys`), then run `npm run build && npm run preview` instead of `npm run dev`. Chrome doesn't support push in incognito windows.

### 4. Log in

Open `http://localhost:5173` and log in with the admin email/password from `backend/.env` (defaults: `admin@grillomillo.local` / `changeme123`).

---

## Deployment

Siehe [DEPLOYMENT.md](DEPLOYMENT.md) für die vollständige Anleitung (Ersteinrichtung, Updates, Backups).
