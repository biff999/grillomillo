package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/models"
)

func (h *Handler) GetRules(w http.ResponseWriter, r *http.Request) {
	rules, err := db.GetRules(h.db)
	if err != nil {
		http.Error(w, `{"error":"could not load rules"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(rules)
}

func (h *Handler) UpdateRules(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleScribbler) && claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"only the scribbler or admin can edit rules"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	rules, err := db.UpdateRules(h.db, req.Content, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"could not update rules"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(rules)
}
