package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"path/filepath"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/avatar"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
)

// UploadAvatar replaces the current user's profile picture. It expects a
// multipart form with an "avatar" file; the image is normalized to a square
// JPEG regardless of the uploaded format.
func (h *Handler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	file, _, err := r.FormFile("avatar")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSONError(w, "Bild ist zu groß", http.StatusRequestEntityTooLarge)
			return
		}
		writeJSONError(w, "Kein Bild übermittelt", http.StatusBadRequest)
		return
	}
	defer file.Close()

	name, err := avatar.Save(h.dataDir, file)
	if err != nil {
		if errors.Is(err, avatar.ErrInvalidImage) {
			writeJSONError(w, "Bildformat wird nicht unterstützt", http.StatusBadRequest)
			return
		}
		log.Printf("ERROR saving avatar: %v", err)
		writeJSONError(w, "Bild konnte nicht gespeichert werden", http.StatusInternalServerError)
		return
	}

	user, previous, err := db.SetUserAvatar(h.db, claims.UserID, &name)
	if err != nil {
		avatar.Delete(h.dataDir, name)
		writeJSONError(w, "Bild konnte nicht gespeichert werden", http.StatusInternalServerError)
		return
	}
	h.deleteAvatarFile(previous)
	json.NewEncoder(w).Encode(user)
}

// DeleteAvatar removes the current user's profile picture.
func (h *Handler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	user, previous, err := db.SetUserAvatar(h.db, claims.UserID, nil)
	if err != nil {
		writeJSONError(w, "Bild konnte nicht entfernt werden", http.StatusInternalServerError)
		return
	}
	h.deleteAvatarFile(previous)
	json.NewEncoder(w).Encode(user)
}

// ServeAvatar serves an avatar file. It is public (images cannot send the
// Bearer token), but file names are random and never listed. A new upload gets
// a new name, so files can be cached forever.
func (h *Handler) ServeAvatar(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !avatar.ValidName(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, filepath.Join(avatar.Dir(h.dataDir), name))
}

func (h *Handler) deleteAvatarFile(name *string) {
	if name == nil {
		return
	}
	if err := avatar.Delete(h.dataDir, *name); err != nil {
		log.Printf("ERROR deleting old avatar %s: %v", *name, err)
	}
}
