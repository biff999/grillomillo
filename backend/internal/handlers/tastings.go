package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
)

func (h *Handler) CreateTasting(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}

	tasting, err := db.CreateTasting(h.db, req.Name, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"could not create tasting"}`, http.StatusInternalServerError)
		return
	}

	// Creator automatically joins
	if err := db.JoinTasting(h.db, tasting.ID, claims.UserID); err != nil {
		http.Error(w, `{"error":"could not join tasting"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tasting)
}

func (h *Handler) ListTastings(w http.ResponseWriter, r *http.Request) {
	tastings, err := db.ListTastings(h.db)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(tastings)
}

func (h *Handler) GetTasting(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	detail, err := db.GetTasting(h.db, id)
	if err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(detail)
}

func (h *Handler) AddTastingItem(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	if locked, err := isTastingLocked(h.db, id); err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	} else if locked {
		http.Error(w, `{"error":"tasting is locked"}`, http.StatusForbidden)
		return
	}

	creatorID, err := db.GetTastingCreator(h.db, id)
	if err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	}
	if creatorID != claims.UserID {
		http.Error(w, `{"error":"only the creator can add items"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Name  string   `json:"name"`
		Price *float64 `json:"price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}

	item, err := db.AddTastingItem(h.db, id, req.Name, req.Price)
	if err != nil {
		http.Error(w, `{"error":"could not add item"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func (h *Handler) RemoveTastingItem(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	itemID, ok := parseItemID(r)
	if !ok {
		http.Error(w, `{"error":"invalid item id"}`, http.StatusBadRequest)
		return
	}

	tastingID, err := db.GetTastingItemTastingID(h.db, itemID)
	if err != nil {
		http.Error(w, `{"error":"item not found"}`, http.StatusNotFound)
		return
	}

	if locked, err := isTastingLocked(h.db, tastingID); err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	} else if locked {
		http.Error(w, `{"error":"tasting is locked"}`, http.StatusForbidden)
		return
	}

	creatorID, err := db.GetTastingCreator(h.db, tastingID)
	if err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	}
	if creatorID != claims.UserID {
		http.Error(w, `{"error":"only the creator can remove items"}`, http.StatusForbidden)
		return
	}

	if err := db.RemoveTastingItem(h.db, itemID); err != nil {
		http.Error(w, `{"error":"could not remove item"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) JoinTasting(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	if locked, err := isTastingLocked(h.db, id); err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	} else if locked {
		http.Error(w, `{"error":"tasting is locked"}`, http.StatusForbidden)
		return
	}

	if err := db.JoinTasting(h.db, id, claims.UserID); err != nil {
		http.Error(w, `{"error":"could not join tasting"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SubmitVote(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	id, ok := parseID(r)
	if !ok {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	if locked, err := isTastingLocked(h.db, id); err != nil {
		http.Error(w, `{"error":"tasting not found"}`, http.StatusNotFound)
		return
	} else if locked {
		http.Error(w, `{"error":"tasting is locked"}`, http.StatusForbidden)
		return
	}

	participant, err := db.IsParticipant(h.db, id, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	if !participant {
		http.Error(w, `{"error":"you must join the tasting first"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Votes []struct {
			ItemID int     `json:"item_id"`
			Score  float64 `json:"score"`
		} `json:"votes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	for _, v := range req.Votes {
		// Validate score: 0-10 in 0.5 steps
		if v.Score < 0 || v.Score > 10 || v.Score*2 != float64(int(v.Score*2)) {
			http.Error(w, `{"error":"score must be 0-10 in 0.5 steps"}`, http.StatusBadRequest)
			return
		}
		// Verify item belongs to this tasting
		itemTastingID, err := db.GetTastingItemTastingID(h.db, v.ItemID)
		if err != nil || itemTastingID != id {
			http.Error(w, `{"error":"invalid item"}`, http.StatusBadRequest)
			return
		}
		if err := db.UpsertVote(h.db, v.ItemID, claims.UserID, v.Score); err != nil {
			http.Error(w, `{"error":"could not save vote"}`, http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseID(r *http.Request) (int, bool) {
	var id int
	if _, err := fmt.Sscanf(r.PathValue("id"), "%d", &id); err != nil {
		return 0, false
	}
	return id, true
}

func parseItemID(r *http.Request) (int, bool) {
	var id int
	if _, err := fmt.Sscanf(r.PathValue("itemId"), "%d", &id); err != nil {
		return 0, false
	}
	return id, true
}

func isTastingLocked(database *sql.DB, tastingID int) (bool, error) {
	createdAt, err := db.GetTastingCreatedAt(database, tastingID)
	if err != nil {
		return false, err
	}
	return time.Now().After(createdAt.Add(7 * 24 * time.Hour)), nil
}
