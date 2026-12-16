package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/backup"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/models"
)

func requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		writeJSONError(w, "admin only", http.StatusForbidden)
		return false
	}
	return true
}

func writeJSONError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

type backupSettingsRequest struct {
	Enabled   bool   `json:"enabled"`
	Endpoint  string `json:"endpoint"`
	Bucket    string `json:"bucket"`
	Prefix    string `json:"prefix"`
	KeyID     string `json:"key_id"`
	AppKey    string `json:"app_key"` // empty = keep stored key
	Retention int    `json:"retention"`
	Weekday   int    `json:"weekday"`
	Hour      int    `json:"hour"`
}

func (req *backupSettingsRequest) toSettings() (*models.BackupSettings, error) {
	prefix := strings.Trim(strings.TrimSpace(req.Prefix), "/")
	if prefix != "" {
		prefix += "/"
	}
	s := &models.BackupSettings{
		Enabled:   req.Enabled,
		Endpoint:  strings.TrimSpace(req.Endpoint),
		Bucket:    strings.TrimSpace(req.Bucket),
		Prefix:    prefix,
		KeyID:     strings.TrimSpace(req.KeyID),
		Retention: req.Retention,
		Weekday:   req.Weekday,
		Hour:      req.Hour,
	}
	if s.Retention < 1 || s.Retention > 52 {
		return nil, errors.New("Anzahl der Backups muss zwischen 1 und 52 liegen")
	}
	if s.Weekday < 0 || s.Weekday > 6 {
		return nil, errors.New("ungültiger Wochentag")
	}
	if s.Hour < 0 || s.Hour > 23 {
		return nil, errors.New("ungültige Uhrzeit")
	}
	return s, nil
}

// GetBackupOverview returns settings (without the secret), recent runs and the next scheduled run.
func (h *Handler) GetBackupOverview(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	settings, err := db.GetBackupSettings(h.db)
	if err != nil {
		writeJSONError(w, "could not load backup settings", http.StatusInternalServerError)
		return
	}
	runs, err := db.ListBackupRuns(h.db, 10)
	if err != nil {
		writeJSONError(w, "could not load backup runs", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{
		"settings":             settings,
		"runs":                 runs,
		"next_run_at":          h.backup.NextRun(settings),
		"encryption_available": h.backup.EncryptionAvailable(),
		"status":               h.backup.Status(),
	})
}

func (h *Handler) UpdateBackupSettings(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	var req backupSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "invalid request", http.StatusBadRequest)
		return
	}
	settings, err := req.toSettings()
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	var appKeyEnc *string
	if req.AppKey != "" {
		enc, err := h.backup.EncryptAppKey(strings.TrimSpace(req.AppKey))
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}
		appKeyEnc = &enc
	}

	if settings.Enabled {
		current, err := db.GetBackupSettings(h.db)
		if err != nil {
			writeJSONError(w, "could not load backup settings", http.StatusInternalServerError)
			return
		}
		hasKey := appKeyEnc != nil || current.HasAppKey
		if settings.Endpoint == "" || settings.Bucket == "" || settings.KeyID == "" || !hasKey {
			writeJSONError(w, "Für automatische Backups müssen alle Zugangsdaten ausgefüllt sein", http.StatusBadRequest)
			return
		}
	}

	if err := db.UpdateBackupSettings(h.db, settings, appKeyEnc); err != nil {
		writeJSONError(w, "could not save backup settings", http.StatusInternalServerError)
		return
	}
	h.GetBackupOverview(w, r)
}

// TestBackupConnection checks the submitted (unsaved) settings against Backblaze.
func (h *Handler) TestBackupConnection(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	var req backupSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "invalid request", http.StatusBadRequest)
		return
	}
	settings, err := req.toSettings()
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := h.backup.TestConnection(ctx, settings, strings.TrimSpace(req.AppKey)); err != nil {
		writeJSONError(w, "Verbindung fehlgeschlagen: "+err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Verbindung erfolgreich"})
}

func (h *Handler) StartBackup(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	run, err := h.backup.Start(models.BackupTriggerManual)
	if errors.Is(err, backup.ErrAlreadyRunning) {
		writeJSONError(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("ERROR starting backup: %v", err)
		writeJSONError(w, "Backup konnte nicht gestartet werden", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(run)
}

func (h *Handler) GetBackupStatus(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	json.NewEncoder(w).Encode(h.backup.Status())
}

func (h *Handler) ListRemoteBackups(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	backups, err := h.backup.ListRemote(ctx)
	if err != nil {
		writeJSONError(w, "Backups konnten nicht geladen werden: "+err.Error(), http.StatusBadGateway)
		return
	}
	json.NewEncoder(w).Encode(backups)
}

// RestoreRemoteBackup starts restoring a backup from the bucket.
func (h *Handler) RestoreRemoteBackup(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	var req struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Key == "" {
		writeJSONError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.backup.StartRestoreFromRemote(req.Key); err != nil {
		writeRestoreStartError(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(h.backup.Status())
}

// RestoreUploadedBackup receives a backup archive (multipart field "file")
// and starts restoring it. The file is streamed to disk, not held in memory.
func (h *Handler) RestoreUploadedBackup(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	if h.backup.Status().Running {
		writeJSONError(w, backup.ErrAlreadyRunning.Error(), http.StatusConflict)
		return
	}

	mr, err := r.MultipartReader()
	if err != nil {
		writeJSONError(w, "invalid request", http.StatusBadRequest)
		return
	}
	var part *multipart.Part
	for {
		p, err := mr.NextPart()
		if err != nil {
			writeJSONError(w, "Keine Datei hochgeladen", http.StatusBadRequest)
			return
		}
		if p.FormName() == "file" {
			part = p
			break
		}
	}
	name := path.Base(part.FileName())
	if !strings.HasSuffix(name, ".tar.gz") && !strings.HasSuffix(name, ".tgz") {
		writeJSONError(w, "Bitte eine .tar.gz-Datei hochladen", http.StatusBadRequest)
		return
	}

	tmp, err := os.CreateTemp("", "grillomillo-upload-*.tar.gz")
	if err != nil {
		writeJSONError(w, "Upload fehlgeschlagen", http.StatusInternalServerError)
		return
	}
	_, err = io.Copy(tmp, part)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp.Name())
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSONError(w, "Datei ist zu groß", http.StatusRequestEntityTooLarge)
			return
		}
		log.Printf("ERROR receiving backup upload: %v", err)
		writeJSONError(w, "Upload fehlgeschlagen", http.StatusBadRequest)
		return
	}

	if err := h.backup.StartRestoreFromFile(tmp.Name(), name); err != nil {
		writeRestoreStartError(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(h.backup.Status())
}

func writeRestoreStartError(w http.ResponseWriter, err error) {
	if errors.Is(err, backup.ErrAlreadyRunning) {
		writeJSONError(w, err.Error(), http.StatusConflict)
		return
	}
	log.Printf("ERROR starting restore: %v", err)
	writeJSONError(w, "Wiederherstellung konnte nicht gestartet werden: "+err.Error(), http.StatusBadRequest)
}
