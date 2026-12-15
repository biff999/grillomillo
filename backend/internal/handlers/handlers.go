package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db           *sql.DB
	tokenService *auth.TokenService
	emailSender  *email.Sender
	baseURL      string
}

func New(database *sql.DB, tokenService *auth.TokenService, emailSender *email.Sender, baseURL string) *Handler {
	return &Handler{db: database, tokenService: tokenService, emailSender: emailSender, baseURL: baseURL}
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
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, `{"error":"email is required"}`, http.StatusBadRequest)
		return
	}

	// Check if user already exists
	if _, err := db.GetUserByEmail(h.db, req.Email); err == nil {
		http.Error(w, `{"error":"user with this email already exists"}`, http.StatusConflict)
		return
	}

	invite, err := db.CreateInvite(h.db, req.Email)
	if err != nil {
		http.Error(w, `{"error":"could not create invite"}`, http.StatusInternalServerError)
		return
	}

	if err := h.emailSender.SendInvite(req.Email, invite.Token, h.baseURL); err != nil {
		http.Error(w, `{"error":"could not send invite email"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invite sent to " + req.Email,
	})
}

func (h *Handler) SetupAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	invite, err := db.GetInviteByToken(h.db, req.Token)
	if err != nil {
		http.Error(w, `{"error":"invalid or expired invite"}`, http.StatusBadRequest)
		return
	}

	if invite.UsedAt != nil {
		http.Error(w, `{"error":"invite already used"}`, http.StatusBadRequest)
		return
	}

	if time.Now().After(invite.ExpiresAt) {
		http.Error(w, `{"error":"invite has expired"}`, http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Password == "" {
		http.Error(w, `{"error":"name and password are required"}`, http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	user, err := db.CreateUser(h.db, invite.Email, string(hash), req.Name, models.RoleMember)
	if err != nil {
		http.Error(w, `{"error":"could not create account"}`, http.StatusConflict)
		return
	}

	if err := db.MarkInviteUsed(h.db, invite.ID); err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	token, err := h.tokenService.Generate(user.ID, string(user.Role))
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	users, err := db.ListUsers(h.db)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(users)
}
