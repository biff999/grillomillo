package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/models"
)

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := db.ListEvents(h.db)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(events)
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	var req struct {
		Title       string  `json:"title"`
		Date        string  `json:"date"`
		Description *string `json:"description"`
		Location    *string `json:"location"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Title == "" || req.Date == "" {
		http.Error(w, `{"error":"title and date are required"}`, http.StatusBadRequest)
		return
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		date, err = time.Parse("2006-01-02T15:04", req.Date)
		if err != nil {
			date, err = time.Parse("2006-01-02", req.Date)
			if err != nil {
				http.Error(w, `{"error":"invalid date format"}`, http.StatusBadRequest)
				return
			}
		}
	}

	// Treat empty strings as nil
	if req.Description != nil && *req.Description == "" {
		req.Description = nil
	}
	if req.Location != nil && *req.Location == "" {
		req.Location = nil
	}

	event, err := db.CreateEvent(h.db, req.Title, date, req.Description, req.Location, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"could not create event"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	creatorID, err := db.GetEventCreator(h.db, id)
	if err != nil {
		http.Error(w, `{"error":"event not found"}`, http.StatusNotFound)
		return
	}
	if creatorID != claims.UserID && claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"not authorized"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Title       string  `json:"title"`
		Date        string  `json:"date"`
		Description *string `json:"description"`
		Location    *string `json:"location"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Title == "" || req.Date == "" {
		http.Error(w, `{"error":"title and date are required"}`, http.StatusBadRequest)
		return
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		date, err = time.Parse("2006-01-02T15:04", req.Date)
		if err != nil {
			date, err = time.Parse("2006-01-02", req.Date)
			if err != nil {
				http.Error(w, `{"error":"invalid date format"}`, http.StatusBadRequest)
				return
			}
		}
	}

	if req.Description != nil && *req.Description == "" {
		req.Description = nil
	}
	if req.Location != nil && *req.Location == "" {
		req.Location = nil
	}

	event, err := db.UpdateEvent(h.db, id, req.Title, date, req.Description, req.Location)
	if err != nil {
		http.Error(w, `{"error":"could not update event"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(event)
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	event, err := db.GetEvent(h.db, id)
	if err != nil {
		http.Error(w, `{"error":"event not found"}`, http.StatusNotFound)
		return
	}
	if event.BirthdayUserID != nil {
		http.Error(w, `{"error":"birthday events cannot be deleted"}`, http.StatusForbidden)
		return
	}
	if event.CreatedBy != claims.UserID && claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"not authorized"}`, http.StatusForbidden)
		return
	}

	if err := db.DeleteEvent(h.db, id); err != nil {
		http.Error(w, `{"error":"event not found"}`, http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RespondToEvent(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	status := models.RSVPStatus(req.Status)
	if status != models.RSVPAccepted && status != models.RSVPDeclined && status != models.RSVPMaybe {
		http.Error(w, `{"error":"status must be accepted, declined, or maybe"}`, http.StatusBadRequest)
		return
	}

	if err := db.UpsertEventResponse(h.db, id, claims.UserID, status); err != nil {
		http.Error(w, `{"error":"could not save response"}`, http.StatusInternalServerError)
		return
	}

	// Return updated event
	event, err := db.GetEvent(h.db, id)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(event)
}
