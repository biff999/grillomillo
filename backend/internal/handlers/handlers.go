package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db           *sql.DB
	tokenService *auth.TokenService
}

func New(database *sql.DB, tokenService *auth.TokenService) *Handler {
	return &Handler{db: database, tokenService: tokenService}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByEmail(h.db, req.Email)
	if err != nil {
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	token, err := h.tokenService.Generate(user.ID, string(user.Role))
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	user, err := db.GetUserByID(h.db, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) InviteUser(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	user, err := db.CreateUser(h.db, req.Email, string(hash), req.Name, models.RoleMember)
	if err != nil {
		http.Error(w, `{"error":"could not create user"}`, http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	users, err := db.ListUsers(h.db)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(users)
}
