package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/biff999/grillomillo/backend/internal/db"
)

func (h *Handler) ListInvites(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	invites, err := db.ListOpenInvites(h.db)
	if err != nil {
		log.Printf("ERROR listing invites: %v", err)
		writeJSONError(w, "internal error", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(invites)
}

func (h *Handler) DeleteInvite(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	id, ok := parseID(r)
	if !ok {
		writeJSONError(w, "invalid id", http.StatusBadRequest)
		return
	}
	err := db.RevokeInvite(h.db, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSONError(w, "invite not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR revoking invite %d: %v", id, err)
		writeJSONError(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
