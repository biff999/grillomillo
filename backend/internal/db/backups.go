package db

import (
	"database/sql"
	"time"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func GetBackupSettings(db *sql.DB) (*models.BackupSettings, error) {
	s := &models.BackupSettings{}
	err := db.QueryRow(`
		SELECT enabled, endpoint, bucket, prefix, key_id, app_key_enc, retention, weekday, hour, updated_at
		FROM backup_settings WHERE id = 1`,
	).Scan(&s.Enabled, &s.Endpoint, &s.Bucket, &s.Prefix, &s.KeyID, &s.AppKeyEnc, &s.Retention, &s.Weekday, &s.Hour, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	s.HasAppKey = s.AppKeyEnc != ""
	return s, nil
}

// UpdateBackupSettings saves the settings. If appKeyEnc is nil, the stored key is kept.
func UpdateBackupSettings(db *sql.DB, s *models.BackupSettings, appKeyEnc *string) error {
	_, err := db.Exec(`
		UPDATE backup_settings SET
			enabled = $1, endpoint = $2, bucket = $3, prefix = $4, key_id = $5,
			retention = $6, weekday = $7, hour = $8,
			app_key_enc = COALESCE($9, app_key_enc),
			updated_at = NOW()
		WHERE id = 1`,
		s.Enabled, s.Endpoint, s.Bucket, s.Prefix, s.KeyID, s.Retention, s.Weekday, s.Hour, appKeyEnc,
	)
	return err
}

func CreateBackupRun(db *sql.DB, trigger string) (*models.BackupRun, error) {
	r := &models.BackupRun{}
	err := db.QueryRow(`
		INSERT INTO backup_runs (trigger, status) VALUES ($1, $2)
		RETURNING id, trigger, status, started_at`,
		trigger, models.BackupStatusRunning,
	).Scan(&r.ID, &r.Trigger, &r.Status, &r.StartedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func FinishBackupRunSuccess(db *sql.DB, id int, objectKey string, size int64) error {
	_, err := db.Exec(`
		UPDATE backup_runs SET status = $2, finished_at = NOW(), object_key = $3, size_bytes = $4
		WHERE id = $1`,
		id, models.BackupStatusSuccess, objectKey, size,
	)
	return err
}

func FinishBackupRunFailed(db *sql.DB, id int, errMsg string) error {
	_, err := db.Exec(`
		UPDATE backup_runs SET status = $2, finished_at = NOW(), error = $3
		WHERE id = $1`,
		id, models.BackupStatusFailed, errMsg,
	)
	return err
}

// FailStaleBackupRuns marks runs left in "running" (e.g. after a server restart) as failed.
func FailStaleBackupRuns(db *sql.DB) error {
	_, err := db.Exec(`
		UPDATE backup_runs SET status = $1, finished_at = NOW(), error = 'Abgebrochen (Server-Neustart)'
		WHERE status = $2`,
		models.BackupStatusFailed, models.BackupStatusRunning,
	)
	return err
}

// ListBackupRuns returns the newest runs first. A limit <= 0 returns all runs.
func ListBackupRuns(db *sql.DB, limit int) ([]models.BackupRun, error) {
	var lim any
	if limit > 0 {
		lim = limit
	}
	rows, err := db.Query(`
		SELECT id, trigger, status, started_at, finished_at, object_key, size_bytes, error
		FROM backup_runs ORDER BY started_at DESC LIMIT $1`, lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	runs := []models.BackupRun{}
	for rows.Next() {
		var r models.BackupRun
		if err := rows.Scan(&r.ID, &r.Trigger, &r.Status, &r.StartedAt, &r.FinishedAt, &r.ObjectKey, &r.SizeBytes, &r.Error); err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// LastScheduledBackupStart returns the start time of the most recent scheduled run, or nil.
func LastScheduledBackupStart(db *sql.DB) (*time.Time, error) {
	var t sql.NullTime
	err := db.QueryRow(`SELECT MAX(started_at) FROM backup_runs WHERE trigger = $1`, models.BackupTriggerScheduled).Scan(&t)
	if err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, nil
	}
	return &t.Time, nil
}

// BackupState is this server's backup configuration and history, which a
// restore must not roll back.
type BackupState struct {
	Settings *models.BackupSettings
	Runs     []models.BackupRun
}

func SnapshotBackupState(db *sql.DB) (*BackupState, error) {
	settings, err := GetBackupSettings(db)
	if err != nil {
		return nil, err
	}
	runs, err := ListBackupRuns(db, 0)
	if err != nil {
		return nil, err
	}
	return &BackupState{Settings: settings, Runs: runs}, nil
}

// RestoreBackupState writes a snapshot back after a restore. Settings are only
// written back if they were configured, so restoring onto a fresh server keeps
// the settings from the backup.
func RestoreBackupState(db *sql.DB, state *BackupState) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if s := state.Settings; s.HasAppKey {
		_, err := tx.Exec(`
			UPDATE backup_settings SET
				enabled = $1, endpoint = $2, bucket = $3, prefix = $4, key_id = $5,
				retention = $6, weekday = $7, hour = $8, app_key_enc = $9, updated_at = $10
			WHERE id = 1`,
			s.Enabled, s.Endpoint, s.Bucket, s.Prefix, s.KeyID, s.Retention, s.Weekday, s.Hour, s.AppKeyEnc, s.UpdatedAt,
		)
		if err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`DELETE FROM backup_runs`); err != nil {
		return err
	}
	for _, r := range state.Runs {
		_, err := tx.Exec(`
			INSERT INTO backup_runs (id, trigger, status, started_at, finished_at, object_key, size_bytes, error)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			r.ID, r.Trigger, r.Status, r.StartedAt, r.FinishedAt, r.ObjectKey, r.SizeBytes, r.Error,
		)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(`SELECT setval(pg_get_serial_sequence('backup_runs', 'id'), COALESCE(MAX(id), 1), MAX(id) IS NOT NULL) FROM backup_runs`)
	if err != nil {
		return err
	}
	return tx.Commit()
}
