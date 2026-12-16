// Package backup creates weekly offsite backups (pg_dump + data directory)
// and uploads them to Backblaze B2 via its S3-compatible API.
package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
	_ "time/tzdata" // the alpine image ships without zoneinfo

	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
	"github.com/biff999/grillomillo/backend/internal/models"
	"github.com/minio/minio-go/v7"
)

var ErrAlreadyRunning = errors.New("es läuft bereits ein Backup oder eine Wiederherstellung")

const runTimeout = 1 * time.Hour

type Phase string

const (
	PhaseIdle    Phase = "idle"
	PhaseDump    Phase = "dump"
	PhaseArchive Phase = "archive"
	PhaseUpload  Phase = "upload"
	PhaseCleanup Phase = "cleanup"

	// Restore phases
	PhaseDownload Phase = "download"
	PhaseExtract  Phase = "extract"
	PhaseDatabase Phase = "database"
	PhaseFiles    Phase = "files"
)

type Operation string

const (
	OpBackup  Operation = "backup"
	OpRestore Operation = "restore"
)

// Status is the live state of the current run, polled by the frontend.
type Status struct {
	Running     bool           `json:"running"`
	Operation   Operation      `json:"operation,omitempty"`
	Phase       Phase          `json:"phase"`
	Progress    float64        `json:"progress"` // 0..1, only meaningful during upload/download
	RunID       int            `json:"run_id,omitempty"`
	StartedAt   *time.Time     `json:"started_at,omitempty"`
	LastRestore *RestoreResult `json:"last_restore,omitempty"`
}

type Service struct {
	db          *sql.DB
	emailSender *email.Sender
	databaseURL string
	dataDir     string
	box         *secretBox
	loc         *time.Location

	mu            sync.Mutex
	status        Status
	transferTotal int64
	transferred   atomic.Int64
	lastRestore   *RestoreResult
}

func NewService(database *sql.DB, sender *email.Sender, databaseURL, dataDir, encryptionKey string) (*Service, error) {
	box, err := newSecretBox(encryptionKey)
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return nil, err
	}
	return &Service{
		db:          database,
		emailSender: sender,
		databaseURL: databaseURL,
		dataDir:     dataDir,
		box:         box,
		loc:         loc,
		status:      Status{Phase: PhaseIdle},
	}, nil
}

func (s *Service) EncryptionAvailable() bool { return s.box != nil }

func (s *Service) EncryptAppKey(plain string) (string, error) { return s.box.encrypt(plain) }

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.status
	if (st.Phase == PhaseUpload || st.Phase == PhaseDownload) && s.transferTotal > 0 {
		st.Progress = min(float64(s.transferred.Load())/float64(s.transferTotal), 1)
	}
	st.LastRestore = s.lastRestore
	return st
}

// NextRun returns the next scheduled run, or nil if scheduling is disabled.
func (s *Service) NextRun(cfg *models.BackupSettings) *time.Time {
	if !cfg.Enabled {
		return nil
	}
	next := lastSlot(time.Now().In(s.loc), cfg.Weekday, cfg.Hour).AddDate(0, 0, 7)
	return &next
}

// TestConnection checks the given settings. An empty appKey falls back to the stored key.
func (s *Service) TestConnection(ctx context.Context, cfg *models.BackupSettings, appKey string) error {
	if appKey == "" {
		var err error
		if appKey, err = s.storedAppKey(); err != nil {
			return err
		}
	}
	client, err := newClient(cfg, appKey)
	if err != nil {
		return err
	}
	return testConnection(ctx, client, cfg)
}

func (s *Service) ListRemote(ctx context.Context) ([]RemoteBackup, error) {
	cfg, err := db.GetBackupSettings(s.db)
	if err != nil {
		return nil, err
	}
	client, err := s.storedClient(cfg)
	if err != nil {
		return nil, err
	}
	return listBackups(ctx, client, cfg)
}

// storedClient builds a B2 client from the saved settings and key.
func (s *Service) storedClient(cfg *models.BackupSettings) (*minio.Client, error) {
	appKey, err := s.storedAppKey()
	if err != nil {
		return nil, err
	}
	return newClient(cfg, appKey)
}

func (s *Service) storedAppKey() (string, error) {
	cfg, err := db.GetBackupSettings(s.db)
	if err != nil {
		return "", err
	}
	if cfg.AppKeyEnc == "" {
		return "", errors.New("es ist kein Application Key gespeichert")
	}
	return s.box.decrypt(cfg.AppKeyEnc)
}

// Start begins a backup in the background and returns the run record.
func (s *Service) Start(trigger string) (*models.BackupRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Running {
		return nil, ErrAlreadyRunning
	}

	cfg, err := db.GetBackupSettings(s.db)
	if err != nil {
		return nil, err
	}
	run, err := db.CreateBackupRun(s.db, trigger)
	if err != nil {
		return nil, err
	}

	s.status = Status{Running: true, Operation: OpBackup, Phase: PhaseDump, RunID: run.ID, StartedAt: &run.StartedAt}
	s.transferTotal = 0
	s.transferred.Store(0)

	go s.execute(run, cfg)
	return run, nil
}

func (s *Service) setPhase(p Phase) {
	s.mu.Lock()
	s.status.Phase = p
	s.mu.Unlock()
}

func (s *Service) execute(run *models.BackupRun, cfg *models.BackupSettings) {
	defer func() {
		s.mu.Lock()
		s.status = Status{Phase: PhaseIdle}
		s.mu.Unlock()
	}()

	key, size, err := s.perform(run, cfg)
	if err != nil {
		log.Printf("ERROR backup run %d failed: %v", run.ID, err)
		if dbErr := db.FinishBackupRunFailed(s.db, run.ID, err.Error()); dbErr != nil {
			log.Printf("ERROR marking backup run %d failed: %v", run.ID, dbErr)
		}
		if run.Trigger == models.BackupTriggerScheduled {
			s.notifyAdmins(err)
		}
		return
	}

	if err := db.FinishBackupRunSuccess(s.db, run.ID, key, size); err != nil {
		log.Printf("ERROR marking backup run %d successful: %v", run.ID, err)
	}
	log.Printf("backup run %d uploaded %s (%d bytes)", run.ID, key, size)
}

func (s *Service) perform(run *models.BackupRun, cfg *models.BackupSettings) (string, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	// Fail fast on bad credentials before doing the expensive work.
	client, err := s.storedClient(cfg)
	if err != nil {
		return "", 0, err
	}

	tmp, err := os.MkdirTemp("", "grillomillo-backup-")
	if err != nil {
		return "", 0, err
	}
	defer os.RemoveAll(tmp)

	s.setPhase(PhaseDump)
	dumpPath := filepath.Join(tmp, "database.sql")
	if err := dumpDatabase(ctx, s.databaseURL, dumpPath); err != nil {
		return "", 0, err
	}

	s.setPhase(PhaseArchive)
	name := objectNamePrefix + run.StartedAt.In(s.loc).Format("20060102-150405") + ".tar.gz"
	archivePath := filepath.Join(tmp, name)
	if err := writeArchive(archivePath, dumpPath, s.dataDir); err != nil {
		return "", 0, fmt.Errorf("Archiv konnte nicht erstellt werden: %w", err)
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", 0, err
	}

	s.startTransfer(PhaseUpload, info.Size())

	key := cfg.Prefix + name
	if err := upload(ctx, client, cfg, key, f, info.Size(), progressCounter{&s.transferred}); err != nil {
		return "", 0, fmt.Errorf("Upload fehlgeschlagen: %w", err)
	}

	s.setPhase(PhaseCleanup)
	deleted, err := applyRetention(ctx, client, cfg, cfg.Retention)
	if err != nil {
		return "", 0, fmt.Errorf("Backup hochgeladen, aber alte Backups konnten nicht gelöscht werden: %w", err)
	}
	if deleted > 0 {
		log.Printf("backup retention: removed %d old backup(s)", deleted)
	}

	return key, info.Size(), nil
}

func (s *Service) startTransfer(p Phase, total int64) {
	s.mu.Lock()
	s.status.Phase = p
	s.transferTotal = total
	s.transferred.Store(0)
	s.mu.Unlock()
}

// progressCounter is fed every chunk minio-go uploads.
type progressCounter struct{ n *atomic.Int64 }

func (p progressCounter) Read(b []byte) (int, error) {
	p.n.Add(int64(len(b)))
	return len(b), nil
}

// Write counts downloaded bytes.
func (p progressCounter) Write(b []byte) (int, error) {
	p.n.Add(int64(len(b)))
	return len(b), nil
}

func (s *Service) notifyAdmins(runErr error) {
	users, err := db.ListUsers(s.db)
	if err != nil {
		log.Printf("ERROR listing users for backup failure mail: %v", err)
		return
	}
	for _, u := range users {
		if u.Role != models.RoleAdmin {
			continue
		}
		if err := s.emailSender.SendBackupFailed(u.Email, u.Name, runErr.Error()); err != nil {
			log.Printf("ERROR sending backup failure mail to %s: %v", u.Email, err)
		}
	}
}

// StartScheduler marks leftover runs as failed and checks every minute
// whether the weekly backup is due.
func (s *Service) StartScheduler() {
	if err := db.FailStaleBackupRuns(s.db); err != nil {
		log.Printf("ERROR cleaning up stale backup runs: %v", err)
	}
	removeRestoreLeftovers(s.dataDir)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.checkSchedule()
		}
	}()
	log.Println("backup scheduler started (weekly)")
}

func (s *Service) checkSchedule() {
	cfg, err := db.GetBackupSettings(s.db)
	if err != nil {
		log.Printf("ERROR loading backup settings: %v", err)
		return
	}
	if !cfg.Enabled {
		return
	}
	last, err := db.LastScheduledBackupStart(s.db)
	if err != nil {
		log.Printf("ERROR loading last backup run: %v", err)
		return
	}
	if !isDue(time.Now().In(s.loc), cfg.Weekday, cfg.Hour, last) {
		return
	}
	if _, err := s.Start(models.BackupTriggerScheduled); err != nil && !errors.Is(err, ErrAlreadyRunning) {
		log.Printf("ERROR starting scheduled backup: %v", err)
	}
}

// lastSlot returns the most recent weekday/hour occurrence at or before now.
func lastSlot(now time.Time, weekday, hour int) time.Time {
	daysBack := (int(now.Weekday()) - weekday + 7) % 7
	slot := time.Date(now.Year(), now.Month(), now.Day()-daysBack, hour, 0, 0, 0, now.Location())
	if slot.After(now) {
		slot = slot.AddDate(0, 0, -7)
	}
	return slot
}

// isDue reports whether a scheduled run should start now: the current slot has
// passed, no scheduled run started since, and the slot is less than a day old
// (so a run missed during downtime is caught up, but enabling backups doesn't
// immediately fire for a slot from last week).
func isDue(now time.Time, weekday, hour int, lastRun *time.Time) bool {
	slot := lastSlot(now, weekday, hour)
	if now.Sub(slot) >= 24*time.Hour {
		return false
	}
	return lastRun == nil || lastRun.Before(slot)
}
