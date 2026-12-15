# Deployment auf einem VPS

Anleitung für das Deployment auf einem frischen Ubuntu/Debian VPS (z.B. Hetzner Cloud) mit einer eigenen Domain.

## Voraussetzungen

- Ein VPS mit Ubuntu 22.04+ oder Debian 12+
- Eine Domain mit DNS-Zugriff
- SMTP-Zugangsdaten für den E-Mail-Versand

## Ersteinrichtung

### 1. Server vorbereiten

```bash
# Docker installieren
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# Ausloggen und wieder einloggen, dann prüfen:
docker --version

# Docker Compose Plugin installieren (falls nicht enthalten)
sudo apt install docker-compose-plugin

# Git installieren
sudo apt install git
```

### 2. Repository klonen

```bash
cd /opt
git clone https://github.com/biff999/grillomillo.git
cd grillomillo
```

### 3. Umgebungsvariablen konfigurieren

```bash
cp .env.prod.example .env
```

Die `.env`-Datei öffnen und **alle** Werte setzen:

| Variable | Beschreibung |
|---|---|
| `POSTGRES_PASSWORD` | Starkes Passwort für die Datenbank (z.B. `openssl rand -hex 24`) |
| `JWT_SECRET` | Langer zufälliger String für Auth-Tokens (z.B. `openssl rand -hex 32`) |
| `ADMIN_EMAIL` | E-Mail für den initialen Admin-Account |
| `ADMIN_PASSWORD` | Passwort für den initialen Admin-Account |
| `BASE_URL` | Domain mit https, z.B. `https://grillomillo.de` |
| `SMTP_HOST` | SMTP-Server (z.B. `smtp.webgo.de`) |
| `SMTP_PORT` | SMTP-Port, in der Regel `587` |
| `SMTP_USER` | SMTP-Login (z.B. `noreply@grillomillo.de`) |
| `SMTP_PASSWORD` | SMTP-Passwort |
| `SMTP_FROM` | Absender-Adresse für E-Mails |
| `VITE_API_URL` | Öffentliche API-URL, z.B. `https://grillomillo.de/api` |
| `BACKUP_ENCRYPTION_KEY` | Verschlüsselt den Backblaze-Schlüssel in der Datenbank (z.B. `openssl rand -hex 32`). Bei Änderung muss der Application Key in der App neu eingegeben werden. |
| `VAPID_PUBLIC_KEY` / `VAPID_PRIVATE_KEY` | Schlüsselpaar für Push-Benachrichtigungen, einmalig erzeugen mit `cd backend && go run ./cmd/vapidkeys`. Nicht mehr ändern: neue Schlüssel machen alle Push-Abos ungültig. Leer lassen = Push aus. |
| `VAPID_SUBJECT` | Kontakt-Adresse für die Push-Dienste, z.B. `admin@grillomillo.de` (Standard: `ADMIN_EMAIL`) |

### 4. Domain konfigurieren

Einen DNS-A-Record für die Domain auf die IP des VPS setzen:

```
grillomillo.de  →  A  →  <VPS-IP>
```

#### Caddy-Konfiguration

Auf dem VPS läuft ein gemeinsamer Caddy-Container unter `/opt/caddy`, der alle Projekte bedient. Die grillomillo-Dienste werden über das externe Docker-Netzwerk `proxy` angebunden.

Den grillomillo-Block in `/opt/caddy/Caddyfile` hinzufügen:

```
grillomillo.de {
    handle /api/* {
        reverse_proxy backend:8080
    }

    handle {
        reverse_proxy frontend:80
    }

    header {
        Strict-Transport-Security "max-age=31536000;"
        X-Content-Type-Options "nosniff"
        X-Frame-Options "DENY"
        Referrer-Policy "same-origin"
    }

    encode gzip
}
```

Falls die Domain nicht `grillomillo.de` ist, den Domainnamen in der ersten Zeile anpassen.

Nach Änderungen am Caddyfile muss der Caddy-Container neu gestartet werden:

```bash
cd /opt/caddy && docker compose restart caddy
```

Caddy kümmert sich automatisch um HTTPS-Zertifikate via Let's Encrypt.

### 5. Starten

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

Beim ersten Start passiert folgendes:

| Service | Rolle |
|---|---|
| `db` | PostgreSQL-Datenbank (Tabellen werden automatisch erstellt) |
| `backend` | Go API-Server (erstellt Admin-User beim ersten Start) |
| `frontend` | Vue-App, ausgeliefert über nginx |

### 6. Prüfen

```bash
# Alle Container prüfen
docker compose -f docker-compose.prod.yml ps

# Backend-Logs ansehen
docker compose -f docker-compose.prod.yml logs backend

# Caddy-Logs ansehen (bei Zertifikatsproblemen)
docker compose -f docker-compose.prod.yml logs caddy
```

Die App ist unter `https://grillomillo.de` erreichbar, sobald DNS propagiert ist und Caddy das Zertifikat geholt hat. Einloggen mit den Admin-Zugangsdaten aus der `.env`.

---

## Updates einspielen

### Automatisch (via GitHub Webhook)

Bei jedem Push auf `main` wird das Deployment automatisch ausgelöst. Dafür läuft ein Webhook-Listener auf dem VPS.

#### Einrichtung

1. `webhook` installieren:

```bash
apt install webhook
```

2. Shared Secret generieren und in `hooks.json` eintragen:

```bash
SECRET=$(openssl rand -hex 32)
echo "Webhook-Secret: $SECRET"
sed -i "s/CHANGE_ME/$SECRET/" /opt/grillomillo/hooks.json
```

3. Systemd-Service erstellen:

```bash
cat > /etc/systemd/system/webhook.service << 'EOF'
[Unit]
Description=Webhook Listener
After=network.target

[Service]
ExecStart=/usr/bin/webhook -hooks /opt/grillomillo/hooks.json -port 9000 -verbose
Restart=always

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now webhook
```

4. Caddy-Route in `/opt/caddy/Caddyfile` hinzufügen (innerhalb des `grillomillo.de`-Blocks):

```
    handle /hooks/* {
        reverse_proxy localhost:9000
    }
```

Danach `cd /opt/caddy && docker compose restart caddy`.

5. GitHub-Webhook einrichten unter **Settings → Webhooks → Add webhook**:

   - **Payload URL:** `https://grillomillo.de/hooks/deploy`
   - **Content type:** `application/json`
   - **Secret:** das generierte Secret von oben
   - **Events:** nur `push`

### Manuell

```bash
cd /opt/grillomillo
git pull
docker compose -f docker-compose.prod.yml up -d --build
```

- Das Datenbank-Volume (`pgdata`) bleibt erhalten — nur Backend und Frontend werden neu gebaut.
- Datenbank-Migrationen laufen automatisch beim Start des Backends.
- Der Neustart dauert in der Regel nur wenige Sekunden.

Bei größeren Updates empfiehlt es sich, vorher ein Backup zu erstellen (siehe unten).

---

## Backups

### Automatische Backups zu Backblaze B2

Admins finden im Menü den Punkt **Backups**. Dort wird ein Backblaze-B2-Bucket hinterlegt; das Backend sichert dann einmal pro Woche (Wochentag und Uhrzeit einstellbar, deutsche Zeit) und löscht ältere Backups über der eingestellten Anzahl. Schlägt ein automatisches Backup fehl, bekommen alle Admins eine E-Mail.

Einrichtung bei Backblaze:

1. Bucket anlegen (privat). Unter *Bucket Settings* den **Endpoint** notieren, z.B. `s3.eu-central-003.backblazeb2.com`.
2. Unter *Application Keys* einen Key anlegen, beschränkt auf diesen Bucket, mit **Read and Write**. `keyID` und `applicationKey` in der App eintragen (der Application Key wird nur einmal angezeigt).
3. In der App „Verbindung testen“, dann „Speichern“ und einmal „Jetzt sichern“.

Jedes Backup ist ein Archiv `grillomillo-backup-JJJJMMTT-HHMMSS.tar.gz` mit:

- `database.sql` – kompletter `pg_dump` (mit `DROP … IF EXISTS`, kann direkt eingespielt werden)
- `data/` – Inhalt des Backend-Datenverzeichnisses (Galerie-Vorschaubilder)

Beim Löschen alter Backups werden alle Dateiversionen in B2 entfernt, es bleiben also keine versteckten Versionen liegen, die Speicher kosten.

**Wiederherstellen aus B2:** Archiv in der Backblaze-Weboberfläche herunterladen und auf den Server kopieren, dann:

```bash
tar -xzf grillomillo-backup-20261215-030000.tar.gz

# Datenbank einspielen (überschreibt alle aktuellen Daten!)
cat database.sql | docker compose -f docker-compose.prod.yml exec -T db \
  psql -U grillomillo grillomillo

# Vorschaubilder zurückkopieren und Backend neu starten
docker compose -f docker-compose.prod.yml cp data/. backend:/app/data/
docker compose -f docker-compose.prod.yml restart backend
```

### Manuelles Backup erstellen

```bash
docker compose -f docker-compose.prod.yml exec db \
  pg_dump -U grillomillo grillomillo > backup_$(date +%Y%m%d_%H%M%S).sql
```

Das erstellt eine Datei wie `backup_20261215_143022.sql` im aktuellen Verzeichnis.

### Automatische Backups (Cronjob)

Tägliches Backup um 3:00 Uhr mit Aufbewahrung der letzten 30 Tage:

```bash
crontab -e
```

Folgende Zeile hinzufügen:

```
0 3 * * * cd /opt/grillomillo && docker compose -f docker-compose.prod.yml exec -T db pg_dump -U grillomillo grillomillo > /opt/backups/grillomillo_$(date +\%Y\%m\%d).sql && find /opt/backups -name "grillomillo_*.sql" -mtime +30 -delete
```

Das Backup-Verzeichnis muss vorher erstellt werden:

```bash
mkdir -p /opt/backups
```

### Backup wiederherstellen

> **Achtung:** Beim Wiederherstellen werden alle aktuellen Daten überschrieben. Vorher unbedingt ein aktuelles Backup erstellen.

```bash
# 1. Aktuelles Backup erstellen (Sicherheitskopie)
docker compose -f docker-compose.prod.yml exec db \
  pg_dump -U grillomillo grillomillo > backup_vor_restore.sql

# 2. Datenbank leeren und Backup einspielen
docker compose -f docker-compose.prod.yml exec -T db \
  psql -U grillomillo -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;" grillomillo

cat backup_20261215_143022.sql | docker compose -f docker-compose.prod.yml exec -T db \
  psql -U grillomillo grillomillo

# 3. Backend neu starten (damit Migrationen ggf. nachlaufen)
docker compose -f docker-compose.prod.yml restart backend
```

### Backup auf einen anderen Rechner kopieren

```bash
# Vom VPS herunterladen
scp root@<VPS-IP>:/opt/backups/grillomillo_20261215.sql ./

# Auf den VPS hochladen
scp grillomillo_20261215.sql root@<VPS-IP>:/opt/grillomillo/
```
