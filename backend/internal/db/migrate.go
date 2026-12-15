package db

import "database/sql"

func Migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			name TEXT NOT NULL DEFAULT '',
			role TEXT NOT NULL DEFAULT 'member',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS invites (
			id SERIAL PRIMARY KEY,
			email TEXT NOT NULL,
			token TEXT UNIQUE NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			used_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS galleries (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			thumbnail_url TEXT NOT NULL DEFAULT '',
			external_url TEXT NOT NULL,
			provider TEXT NOT NULL DEFAULT 'google_photos',
			tags TEXT NOT NULL DEFAULT '',
			source_created_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS tastings (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			created_by INTEGER NOT NULL REFERENCES users(id),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS tasting_items (
			id SERIAL PRIMARY KEY,
			tasting_id INTEGER NOT NULL REFERENCES tastings(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			price DOUBLE PRECISION
		);
		CREATE TABLE IF NOT EXISTS tasting_participants (
			tasting_id INTEGER NOT NULL REFERENCES tastings(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id),
			joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (tasting_id, user_id)
		);
		CREATE TABLE IF NOT EXISTS tasting_votes (
			id SERIAL PRIMARY KEY,
			tasting_item_id INTEGER NOT NULL REFERENCES tasting_items(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id),
			score DOUBLE PRECISION NOT NULL,
			UNIQUE (tasting_item_id, user_id)
		);
		CREATE TABLE IF NOT EXISTS events (
			id SERIAL PRIMARY KEY,
			title TEXT NOT NULL,
			date TIMESTAMPTZ NOT NULL,
			description TEXT,
			location TEXT,
			created_by INTEGER NOT NULL REFERENCES users(id),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS event_responses (
			event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
			user_id INTEGER NOT NULL REFERENCES users(id),
			status TEXT NOT NULL,
			PRIMARY KEY (event_id, user_id)
		);
		CREATE TABLE IF NOT EXISTS rules (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			content TEXT NOT NULL DEFAULT '',
			updated_by INTEGER REFERENCES users(id),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		INSERT INTO rules (id, content) VALUES (1, '') ON CONFLICT DO NOTHING;

		ALTER TABLE invites ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'member';

		ALTER TABLE event_responses ADD COLUMN IF NOT EXISTS reminder_sent_at TIMESTAMPTZ;

		CREATE TABLE IF NOT EXISTS password_resets (
			id SERIAL PRIMARY KEY,
			email TEXT NOT NULL,
			token TEXT UNIQUE NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			used_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		ALTER TABLE users ADD COLUMN IF NOT EXISTS birthday DATE;

		CREATE TABLE IF NOT EXISTS notification_preferences (
			user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			event_reminders BOOLEAN NOT NULL DEFAULT TRUE,
			birthday_reminders BOOLEAN NOT NULL DEFAULT TRUE
		);

		-- Track which birthday events were auto-generated so we can clean up
		ALTER TABLE events ADD COLUMN IF NOT EXISTS birthday_user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;
		ALTER TABLE events ADD COLUMN IF NOT EXISTS birthday_notified_at TIMESTAMPTZ;

		-- Offsite backups to Backblaze B2 (S3-compatible API)
		CREATE TABLE IF NOT EXISTS backup_settings (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			enabled BOOLEAN NOT NULL DEFAULT FALSE,
			endpoint TEXT NOT NULL DEFAULT '',
			bucket TEXT NOT NULL DEFAULT '',
			prefix TEXT NOT NULL DEFAULT 'grillomillo/',
			key_id TEXT NOT NULL DEFAULT '',
			app_key_enc TEXT NOT NULL DEFAULT '',
			retention INTEGER NOT NULL DEFAULT 4,
			weekday INTEGER NOT NULL DEFAULT 0,
			hour INTEGER NOT NULL DEFAULT 3,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		INSERT INTO backup_settings (id) VALUES (1) ON CONFLICT DO NOTHING;

		CREATE TABLE IF NOT EXISTS backup_runs (
			id SERIAL PRIMARY KEY,
			trigger TEXT NOT NULL,
			status TEXT NOT NULL,
			started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			finished_at TIMESTAMPTZ,
			object_key TEXT,
			size_bytes BIGINT,
			error TEXT
		);

		-- Channel switch: event/birthday toggles decide what is sent, this decides whether by email.
		ALTER TABLE notification_preferences ADD COLUMN IF NOT EXISTS email_enabled BOOLEAN NOT NULL DEFAULT TRUE;

		-- Web Push: one row per browser/device that opted in
		CREATE TABLE IF NOT EXISTS push_subscriptions (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			endpoint TEXT UNIQUE NOT NULL,
			p256dh TEXT NOT NULL,
			auth TEXT NOT NULL,
			user_agent TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS push_subscriptions_user_id_idx ON push_subscriptions (user_id);
	`)
	return err
}
