package backup

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/biff999/grillomillo/backend/internal/db"
)

// RestoreResult describes the last finished restore. It is kept in memory
// only: the database itself is replaced by a restore, so it can't live there.
type RestoreResult struct {
	Source     string    `json:"source"`
	FinishedAt time.Time `json:"finished_at"`
	Error      string    `json:"error,omitempty"`
}

// Staging directories inside dataDir. They live there (and not in /tmp) so
// the final swap is a cheap rename on the same filesystem.
const (
	stagingPrefix = ".restore-"
	oldPrefix     = ".old-"
)

func isRestoreTemp(name string) bool {
	return strings.HasPrefix(name, stagingPrefix) || strings.HasPrefix(name, oldPrefix)
}

// StartRestoreFromRemote downloads a backup from the bucket and restores it in the background.
func (s *Service) StartRestoreFromRemote(key string) error {
	cfg, err := db.GetBackupSettings(s.db)
	if err != nil {
		return err
	}
	if !isBackupKey(cfg, key) {
		return errors.New("unbekanntes Backup")
	}
	client, err := s.storedClient(cfg)
	if err != nil {
		return err
	}
	if err := s.beginRestore(PhaseDownload); err != nil {
		return err
	}

	go s.runRestore(path.Base(key), func(ctx context.Context, archivePath string) error {
		f, err := os.Create(archivePath)
		if err != nil {
			return err
		}
		defer f.Close()
		onSize := func(size int64) { s.startTransfer(PhaseDownload, size) }
		w := io.MultiWriter(f, progressCounter{&s.transferred})
		if err := download(ctx, client, cfg, key, w, onSize); err != nil {
			return fmt.Errorf("Download fehlgeschlagen: %w", err)
		}
		return f.Close()
	})
	return nil
}

// StartRestoreFromFile restores an uploaded archive in the background. The
// service takes ownership of the file and deletes it when done.
func (s *Service) StartRestoreFromFile(filePath, name string) error {
	if err := s.beginRestore(PhaseExtract); err != nil {
		os.Remove(filePath)
		return err
	}
	go s.runRestore(name, func(_ context.Context, archivePath string) error {
		defer os.Remove(filePath)
		return os.Rename(filePath, archivePath)
	})
	return nil
}

func (s *Service) beginRestore(phase Phase) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Running {
		return ErrAlreadyRunning
	}
	now := time.Now()
	s.status = Status{Running: true, Operation: OpRestore, Phase: phase, StartedAt: &now}
	s.transferTotal = 0
	s.transferred.Store(0)
	return nil
}

func (s *Service) runRestore(source string, fetch func(ctx context.Context, archivePath string) error) {
	err := s.performRestore(fetch)

	result := &RestoreResult{Source: source, FinishedAt: time.Now()}
	if err != nil {
		log.Printf("ERROR restore of %s failed: %v", source, err)
		result.Error = err.Error()
	} else {
		log.Printf("restored backup %s", source)
	}

	s.mu.Lock()
	s.status = Status{Phase: PhaseIdle}
	s.lastRestore = result
	s.mu.Unlock()
}

func (s *Service) performRestore(fetch func(ctx context.Context, archivePath string) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	tmp, err := os.MkdirTemp("", "grillomillo-restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	archivePath := filepath.Join(tmp, "backup.tar.gz")
	if err := fetch(ctx, archivePath); err != nil {
		return err
	}

	// Unpack everything first: a broken archive must fail before anything is touched.
	s.setPhase(PhaseExtract)
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(s.dataDir, stagingPrefix)
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	dumpPath := filepath.Join(tmp, "database.sql")
	if err := extractArchive(archivePath, dumpPath, staging); err != nil {
		return err
	}
	os.Remove(archivePath) // free disk space early

	// Backup settings and run history describe this server, not the restored
	// content: keep them as they are.
	state, err := db.SnapshotBackupState(s.db)
	if err != nil {
		return err
	}

	s.setPhase(PhaseDatabase)
	if err := restoreDatabase(ctx, s.databaseURL, dumpPath); err != nil {
		return err
	}
	// An older backup may lack newer tables or columns.
	if err := db.Migrate(s.db); err != nil {
		return fmt.Errorf("Datenbank wiederhergestellt, aber Migration fehlgeschlagen: %w", err)
	}
	if err := db.RestoreBackupState(s.db, state); err != nil {
		return fmt.Errorf("Datenbank wiederhergestellt, aber Backup-Einstellungen konnten nicht übernommen werden: %w", err)
	}

	s.setPhase(PhaseFiles)
	if err := swapDataDir(s.dataDir, staging); err != nil {
		return fmt.Errorf("Datenbank wiederhergestellt, aber Dateien konnten nicht ersetzt werden: %w", err)
	}
	return nil
}

// extractArchive writes database.sql to dumpPath and the data/ tree into dataDest.
func extractArchive(archivePath, dumpPath, dataDest string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return errors.New("die Datei ist kein gültiges .tar.gz-Archiv")
	}
	defer gz.Close()
	tr := tar.NewReader(gz)

	foundDump := false
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("Archiv ist beschädigt: %w", err)
		}

		if !filepath.IsLocal(filepath.FromSlash(hdr.Name)) {
			return fmt.Errorf("Archiv enthält einen ungültigen Pfad: %s", hdr.Name)
		}
		name := path.Clean(hdr.Name)
		switch {
		case name == "database.sql" && hdr.Typeflag == tar.TypeReg:
			if err := writeFile(dumpPath, tr); err != nil {
				return err
			}
			foundDump = true

		case strings.HasPrefix(name, "data/"):
			rel := strings.TrimPrefix(name, "data/")
			target := filepath.Join(dataDest, filepath.FromSlash(rel))
			switch hdr.Typeflag {
			case tar.TypeDir:
				if err := os.MkdirAll(target, 0o755); err != nil {
					return err
				}
			case tar.TypeReg:
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					return err
				}
				if err := writeFile(target, tr); err != nil {
					return err
				}
			}
			// Links and other special files are skipped.
		}
	}

	if !foundDump {
		return errors.New("Archiv enthält keine database.sql, ist das ein Grillomillo-Backup?")
	}
	return nil
}

func writeFile(target string, r io.Reader) error {
	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// restoreDatabase replays the plain SQL dump with psql in a single
// transaction, so a failing dump leaves the database untouched.
func restoreDatabase(ctx context.Context, databaseURL, dumpPath string) error {
	if _, err := exec.LookPath("psql"); err != nil {
		return errors.New("psql ist nicht installiert")
	}
	dump, err := os.Open(dumpPath)
	if err != nil {
		return err
	}
	defer dump.Close()

	key, err := randomKey()
	if err != nil {
		return err
	}

	connStr, password := splitPassword(databaseURL)
	cmd := exec.CommandContext(ctx, "psql",
		"--no-psqlrc", "--quiet", "--single-transaction",
		"--set", "ON_ERROR_STOP=1",
		"--dbname", connStr,
		"--file", "-",
	)
	cmd.Env = os.Environ()
	if password != "" {
		cmd.Env = append(cmd.Env, "PGPASSWORD="+password)
	}
	pr, pw := io.Pipe()
	cmd.Stdin = pr
	cmd.Stdout = io.Discard
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { pw.CloseWithError(filterDump(dump, pw, key)) }()
	err = cmd.Wait()
	pr.Close()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("Datenbank-Wiederherstellung fehlgeschlagen: %s", msg)
	}
	return nil
}

var restrictLine = regexp.MustCompile(`^\\(un)?restrict [A-Za-z0-9]+$`)

// filterDump puts psql into restricted mode (no backslash commands such as
// \! for shell access) before the dump runs, so an uploaded file can only
// contain SQL. The dump's own \restrict / \unrestrict lines (pg_dump ≥ 16.10)
// are dropped, as they would end our restriction.
func filterDump(r io.Reader, w io.Writer, key string) error {
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "\\restrict %s\n", key); err != nil {
		return err
	}
	br := bufio.NewReaderSize(r, 1<<20)
	inCopy := false
	for {
		line, err := br.ReadString('\n')
		if len(line) > 0 {
			trimmed := strings.TrimRight(line, "\r\n")
			switch {
			case inCopy:
				inCopy = trimmed != `\.`
			case restrictLine.MatchString(trimmed):
				line = ""
			case strings.HasPrefix(trimmed, "COPY ") && strings.HasSuffix(trimmed, "FROM stdin;"):
				inCopy = true
			}
			if _, werr := bw.WriteString(line); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return bw.Flush()
}

func randomKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// swapDataDir replaces the contents of dataDir with the contents of staging
// (a subdirectory of dataDir). On failure it tries to put the old files back.
func swapDataDir(dataDir, staging string) error {
	old, err := os.MkdirTemp(dataDir, oldPrefix)
	if err != nil {
		return err
	}

	current, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	var moved []string
	rollback := func() {
		for _, name := range moved {
			os.Rename(filepath.Join(old, name), filepath.Join(dataDir, name))
		}
		os.RemoveAll(old)
	}
	for _, e := range current {
		if isRestoreTemp(e.Name()) {
			continue
		}
		if err := os.Rename(filepath.Join(dataDir, e.Name()), filepath.Join(old, e.Name())); err != nil {
			rollback()
			return err
		}
		moved = append(moved, e.Name())
	}

	restored, err := os.ReadDir(staging)
	if err != nil {
		rollback()
		return err
	}
	for _, e := range restored {
		if err := os.Rename(filepath.Join(staging, e.Name()), filepath.Join(dataDir, e.Name())); err != nil {
			return err
		}
	}
	return os.RemoveAll(old)
}

// removeRestoreLeftovers deletes staging dirs of a restore interrupted by a restart.
func removeRestoreLeftovers(dataDir string) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() && isRestoreTemp(e.Name()) {
			if err := os.RemoveAll(filepath.Join(dataDir, e.Name())); err != nil {
				log.Printf("ERROR removing restore leftover %s: %v", e.Name(), err)
			}
		}
	}
}
