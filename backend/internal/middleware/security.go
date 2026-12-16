package middleware

import "net/http"

const maxBodySize = 1 << 20 // 1MB

// RestoreUploadPath receives whole backup archives (database + all images).
const (
	RestoreUploadPath    = "/api/admin/backup/restore/upload"
	maxRestoreUploadSize = 20 << 30 // 20GB
)

func Security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Body != nil {
			limit := int64(maxBodySize)
			if r.URL.Path == RestoreUploadPath {
				limit = maxRestoreUploadSize
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		next.ServeHTTP(w, r)
	})
}
