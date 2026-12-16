package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/biff999/grillomillo/backend/internal/models"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// objectNamePrefix is prepended (after the configured prefix) to every backup
// object. Retention only ever touches objects starting with it.
const objectNamePrefix = "grillomillo-backup-"

type RemoteBackup struct {
	Key          string `json:"key"`
	Size         int64  `json:"size"`
	LastModified string `json:"last_modified"`
}

// parseEndpoint accepts "s3.eu-central-003.backblazeb2.com" or a full URL.
// An explicit http:// disables TLS (useful for a local MinIO when testing).
func parseEndpoint(endpoint string) (host string, secure bool) {
	e := strings.TrimSpace(endpoint)
	secure = true
	switch {
	case strings.HasPrefix(e, "https://"):
		e = strings.TrimPrefix(e, "https://")
	case strings.HasPrefix(e, "http://"):
		e = strings.TrimPrefix(e, "http://")
		secure = false
	}
	return strings.TrimRight(e, "/"), secure
}

// regionFromEndpoint extracts "eu-central-003" from "s3.eu-central-003.backblazeb2.com".
func regionFromEndpoint(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) >= 3 && parts[0] == "s3" {
		return parts[1]
	}
	return ""
}

func newClient(s *models.BackupSettings, appKey string) (*minio.Client, error) {
	if s.Endpoint == "" || s.Bucket == "" || s.KeyID == "" || appKey == "" {
		return nil, errors.New("Backblaze-Zugangsdaten sind unvollständig")
	}
	host, secure := parseEndpoint(s.Endpoint)
	client, err := minio.New(host, &minio.Options{
		Creds:  credentials.NewStaticV4(s.KeyID, appKey, ""),
		Secure: secure,
		Region: regionFromEndpoint(host),
	})
	if err != nil {
		return nil, fmt.Errorf("ungültiger Endpoint: %w", err)
	}
	return client, nil
}

func backupPrefix(s *models.BackupSettings) string {
	return s.Prefix + objectNamePrefix
}

// testConnection lists at most one object, which checks credentials, bucket
// and list permission (needed for retention) in one call.
func testConnection(ctx context.Context, client *minio.Client, s *models.BackupSettings) error {
	for obj := range client.ListObjects(ctx, s.Bucket, minio.ListObjectsOptions{Prefix: s.Prefix, MaxKeys: 1}) {
		if obj.Err != nil {
			return obj.Err
		}
		break
	}
	return nil
}

func upload(ctx context.Context, client *minio.Client, s *models.BackupSettings, key string, r io.Reader, size int64, progress io.Reader) error {
	_, err := client.PutObject(ctx, s.Bucket, key, r, size, minio.PutObjectOptions{
		ContentType:    "application/gzip",
		Progress:       progress,
		SendContentMd5: true,
	})
	return err
}

func listBackups(ctx context.Context, client *minio.Client, s *models.BackupSettings) ([]RemoteBackup, error) {
	result := []RemoteBackup{}
	for obj := range client.ListObjects(ctx, s.Bucket, minio.ListObjectsOptions{Prefix: backupPrefix(s)}) {
		if obj.Err != nil {
			return nil, obj.Err
		}
		if !strings.HasSuffix(obj.Key, ".tar.gz") {
			continue
		}
		result = append(result, RemoteBackup{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	// Keys contain a sortable timestamp: newest first.
	sort.Slice(result, func(i, j int) bool { return result[i].Key > result[j].Key })
	return result, nil
}

// applyRetention keeps the newest `keep` backups and permanently removes older
// ones. B2 buckets keep old file versions by default, and a plain delete only
// hides a file, so every version of an expired backup is removed explicitly.
func applyRetention(ctx context.Context, client *minio.Client, s *models.BackupSettings, keep int) (int, error) {
	versions := map[string][]string{}
	live := map[string]bool{}
	opts := minio.ListObjectsOptions{Prefix: backupPrefix(s), WithVersions: true, Recursive: true}
	for obj := range client.ListObjects(ctx, s.Bucket, opts) {
		if obj.Err != nil {
			return 0, obj.Err
		}
		versions[obj.Key] = append(versions[obj.Key], obj.VersionID)
		if obj.IsLatest && !obj.IsDeleteMarker {
			live[obj.Key] = true
		}
	}

	keys := make([]string, 0, len(live))
	for k := range live {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	if len(keys) <= keep {
		return 0, nil
	}

	deleted := 0
	for _, key := range keys[keep:] {
		for _, v := range versions[key] {
			if err := client.RemoveObject(ctx, s.Bucket, key, minio.RemoveObjectOptions{VersionID: v}); err != nil {
				return deleted, fmt.Errorf("%s konnte nicht gelöscht werden: %w", key, err)
			}
		}
		deleted++
	}
	return deleted, nil
}

// isBackupKey reports whether key names a backup object this app created.
func isBackupKey(s *models.BackupSettings, key string) bool {
	return strings.HasPrefix(key, backupPrefix(s)) && strings.HasSuffix(key, ".tar.gz") && !strings.Contains(key, "..")
}

// download writes the object to w. It reports the object size via onSize
// before the body is copied, so progress can be shown.
func download(ctx context.Context, client *minio.Client, s *models.BackupSettings, key string, w io.Writer, onSize func(int64)) error {
	obj, err := client.GetObject(ctx, s.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer obj.Close()
	info, err := obj.Stat()
	if err != nil {
		return err
	}
	onSize(info.Size)
	_, err = io.Copy(w, obj)
	return err
}
