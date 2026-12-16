package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// dumpDatabase runs pg_dump into a plain SQL file. The password is passed via
// PGPASSWORD so it doesn't show up in the process list.
func dumpDatabase(ctx context.Context, databaseURL, outPath string) error {
	if _, err := exec.LookPath("pg_dump"); err != nil {
		return errors.New("pg_dump ist nicht installiert")
	}

	connStr, password := splitPassword(databaseURL)
	cmd := exec.CommandContext(ctx, "pg_dump",
		"--no-owner", "--no-privileges", "--clean", "--if-exists",
		"--file", outPath,
		"--dbname", connStr,
	)
	cmd.Env = os.Environ()
	if password != "" {
		cmd.Env = append(cmd.Env, "PGPASSWORD="+password)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("pg_dump fehlgeschlagen: %s", msg)
	}
	return nil
}

func splitPassword(databaseURL string) (string, string) {
	u, err := url.Parse(databaseURL)
	if err != nil || u.User == nil {
		return databaseURL, ""
	}
	password, ok := u.User.Password()
	if !ok {
		return databaseURL, ""
	}
	u.User = url.User(u.User.Username())
	return u.String(), password
}

// writeArchive creates a .tar.gz with database.sql at the root and the
// contents of dataDir under data/. A missing dataDir is skipped.
func writeArchive(outPath, dumpPath, dataDir string) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)

	if err := addFile(tw, dumpPath, "database.sql"); err != nil {
		return err
	}

	if info, err := os.Stat(dataDir); err == nil && info.IsDir() {
		err := filepath.WalkDir(dataDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(dataDir, path)
			if err != nil {
				return err
			}
			// Staging dirs of a restore are not part of the data.
			if d.IsDir() && isRestoreTemp(rel) {
				return filepath.SkipDir
			}
			if !d.Type().IsRegular() {
				return nil
			}
			return addFile(tw, path, filepath.ToSlash(filepath.Join("data", rel)))
		})
		if err != nil {
			return fmt.Errorf("Datenverzeichnis konnte nicht gelesen werden: %w", err)
		}
	}

	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return f.Close()
}

func addFile(tw *tar.Writer, path, name string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	hdr, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}
	hdr.Name = name
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}
