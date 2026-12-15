package models

import "time"

type BackupSettings struct {
	Enabled   bool      `json:"enabled"`
	Endpoint  string    `json:"endpoint"`
	Bucket    string    `json:"bucket"`
	Prefix    string    `json:"prefix"`
	KeyID     string    `json:"key_id"`
	AppKeyEnc string    `json:"-"`
	HasAppKey bool      `json:"has_app_key"`
	Retention int       `json:"retention"`
	Weekday   int       `json:"weekday"` // 0 = Sunday … 6 = Saturday
	Hour      int       `json:"hour"`    // 0–23, Europe/Berlin
	UpdatedAt time.Time `json:"updated_at"`
}

const (
	BackupTriggerManual    = "manual"
	BackupTriggerScheduled = "scheduled"

	BackupStatusRunning = "running"
	BackupStatusSuccess = "success"
	BackupStatusFailed  = "failed"
)

type BackupRun struct {
	ID         int        `json:"id"`
	Trigger    string     `json:"trigger"`
	Status     string     `json:"status"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	ObjectKey  *string    `json:"object_key,omitempty"`
	SizeBytes  *int64     `json:"size_bytes,omitempty"`
	Error      *string    `json:"error,omitempty"`
}
