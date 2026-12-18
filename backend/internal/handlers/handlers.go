package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/backup"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
	"github.com/biff999/grillomillo/backend/internal/gallery"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db           *sql.DB
	tokenService *auth.TokenService
	emailSender  *email.Sender
	baseURL      string
	dataDir      string
	backup       *backup.Service
}

func New(database *sql.DB, tokenService *auth.TokenService, emailSender *email.Sender, backupService *backup.Service, baseURL, dataDir string) *Handler {
	return &Handler{db: database, tokenService: tokenService, emailSender: emailSender, backup: backupService, baseURL: baseURL, dataDir: dataDir}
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

	if err := h.startSession(w, user); err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

// startSession sets the HttpOnly session cookie for the user.
func (h *Handler) startSession(w http.ResponseWriter, user *models.User) error {
	token, err := h.tokenService.Generate(user.ID, string(user.Role))
	if err != nil {
		return err
	}
	http.SetCookie(w, h.sessionCookie(token, int(auth.TokenLifetime.Seconds())))
	return nil
}

// sessionCookie builds the session cookie. maxAge < 0 deletes it. It is only
// Secure when the app runs on HTTPS, so local development over HTTP works.
func (h *Handler) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     auth.CookieName,
		Value:    value,
		Path:     "/api",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   strings.HasPrefix(h.baseURL, "https://"),
		SameSite: http.SameSiteStrictMode,
	}
}

// Logout deletes the session cookie. It is public so that an expired session
// can always be cleared.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, h.sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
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

func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	var req struct {
		Name     string  `json:"name"`
		Birthday *string `json:"birthday"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}

	// Validate birthday format if provided
	if req.Birthday != nil && *req.Birthday != "" {
		if _, err := time.Parse("2006-01-02", *req.Birthday); err != nil {
			http.Error(w, `{"error":"invalid birthday format, use YYYY-MM-DD"}`, http.StatusBadRequest)
			return
		}
	} else {
		req.Birthday = nil
	}

	user, err := db.UpdateUserProfile(h.db, claims.UserID, req.Name, req.Birthday)
	if err != nil {
		http.Error(w, `{"error":"could not update profile"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) GetNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	prefs, err := db.GetNotificationPreferences(h.db, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(prefs)
}

func (h *Handler) UpdateNotificationPreferences(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	var req struct {
		EventReminders    bool `json:"event_reminders"`
		BirthdayReminders bool `json:"birthday_reminders"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	prefs, err := db.UpsertNotificationPreferences(h.db, claims.UserID, req.EventReminders, req.BirthdayReminders)
	if err != nil {
		http.Error(w, `{"error":"could not update preferences"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(prefs)
}

func (h *Handler) InviteUser(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, `{"error":"email is required"}`, http.StatusBadRequest)
		return
	}

	role := req.Role
	if role == "" {
		role = string(models.RoleMember)
	}
	if role != string(models.RoleMember) && role != string(models.RoleScribbler) {
		http.Error(w, `{"error":"invalid role"}`, http.StatusBadRequest)
		return
	}

	// Check if user already exists
	if _, err := db.GetUserByEmail(h.db, req.Email); err == nil {
		http.Error(w, `{"error":"user with this email already exists"}`, http.StatusConflict)
		return
	}

	invite, err := db.CreateInvite(h.db, req.Email, role)
	if err != nil {
		http.Error(w, `{"error":"could not create invite"}`, http.StatusInternalServerError)
		return
	}

	go func() {
		if err := h.emailSender.SendInvite(req.Email, invite.Token, h.baseURL); err != nil {
			log.Printf("ERROR sending invite email to %s: %v", req.Email, err)
		} else {
			log.Printf("invite email sent to %s", req.Email)
		}
	}()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Einladung wird an " + req.Email + " gesendet",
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

	role := models.Role(invite.Role)
	if role == "" {
		role = models.RoleMember
	}
	user, err := db.CreateUser(h.db, invite.Email, string(hash), req.Name, role)
	if err != nil {
		http.Error(w, `{"error":"could not create account"}`, http.StatusConflict)
		return
	}

	if err := db.MarkInviteUsed(h.db, invite.ID); err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	if err := h.startSession(w, user); err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	// Always return success to avoid leaking whether the email exists
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Falls ein Konto mit dieser E-Mail existiert, wurde ein Link zum Zurücksetzen gesendet.",
	})

	if req.Email == "" {
		return
	}

	// Check if user exists, silently return if not
	if _, err := db.GetUserByEmail(h.db, req.Email); err != nil {
		return
	}

	reset, err := db.CreatePasswordReset(h.db, req.Email)
	if err != nil {
		log.Printf("ERROR creating password reset for %s: %v", req.Email, err)
		return
	}

	go func() {
		if err := h.emailSender.SendPasswordReset(req.Email, reset.Token, h.baseURL); err != nil {
			log.Printf("ERROR sending password reset email to %s: %v", req.Email, err)
		} else {
			log.Printf("password reset email sent to %s", req.Email)
		}
	}()
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Password == "" {
		http.Error(w, `{"error":"password is required"}`, http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		http.Error(w, `{"error":"password must be at least 8 characters"}`, http.StatusBadRequest)
		return
	}

	reset, err := db.GetPasswordResetByToken(h.db, req.Token)
	if err != nil {
		http.Error(w, `{"error":"invalid or expired link"}`, http.StatusBadRequest)
		return
	}

	if reset.UsedAt != nil {
		http.Error(w, `{"error":"link already used"}`, http.StatusBadRequest)
		return
	}

	if time.Now().After(reset.ExpiresAt) {
		http.Error(w, `{"error":"link has expired"}`, http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	if err := db.UpdateUserPassword(h.db, reset.Email, string(hash)); err != nil {
		http.Error(w, `{"error":"could not update password"}`, http.StatusInternalServerError)
		return
	}

	if err := db.MarkPasswordResetUsed(h.db, reset.ID); err != nil {
		log.Printf("ERROR marking password reset used: %v", err)
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Passwort wurde zurückgesetzt.",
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

func (h *Handler) ListGalleries(w http.ResponseWriter, r *http.Request) {
	galleries, err := db.ListGalleries(h.db)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(galleries)
}

// FetchGalleryMetadata fetches metadata from a URL (admin only).
// Used by the frontend to preview before saving.
func (h *Handler) FetchGalleryMetadata(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, `{"error":"url is required"}`, http.StatusBadRequest)
		return
	}

	meta, err := gallery.FetchMetadata(req.URL)
	if err != nil {
		http.Error(w, `{"error":"could not fetch metadata"}`, http.StatusBadGateway)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"title":         meta.Title,
		"thumbnail_url": meta.ThumbnailURL,
		"provider":      string(meta.Provider),
	})
}

func (h *Handler) CreateGallery(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Name            string   `json:"name"`
		ThumbnailURL    string   `json:"thumbnail_url"`
		ExternalURL     string   `json:"external_url"`
		Provider        string   `json:"provider"`
		Tags            []string `json:"tags"`
		SourceCreatedAt string   `json:"source_created_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.ExternalURL == "" || req.SourceCreatedAt == "" {
		http.Error(w, `{"error":"external_url and source_created_at are required"}`, http.StatusBadRequest)
		return
	}

	// If name/thumbnail not provided, try to fetch from URL
	if req.Name == "" || req.ThumbnailURL == "" {
		meta, err := gallery.FetchMetadata(req.ExternalURL)
		if err == nil {
			if req.Name == "" {
				req.Name = meta.Title
			}
			if req.ThumbnailURL == "" {
				req.ThumbnailURL = meta.ThumbnailURL
			}
			if req.Provider == "" {
				req.Provider = string(meta.Provider)
			}
		}
	}

	if req.Name == "" {
		http.Error(w, `{"error":"name is required (could not be fetched automatically)"}`, http.StatusBadRequest)
		return
	}

	// Download and cache thumbnail locally
	if req.ThumbnailURL != "" {
		localPath, err := gallery.DownloadThumbnail(req.ThumbnailURL, h.dataDir)
		if err == nil && localPath != "" {
			req.ThumbnailURL = localPath
		}
	}

	sourceCreatedAt, err := time.Parse(time.RFC3339, req.SourceCreatedAt)
	if err != nil {
		sourceCreatedAt, err = time.Parse("2006-01-02", req.SourceCreatedAt)
		if err != nil {
			http.Error(w, `{"error":"invalid date format, use YYYY-MM-DD or RFC3339"}`, http.StatusBadRequest)
			return
		}
	}

	provider := models.GalleryProvider(req.Provider)
	if provider == "" {
		provider = models.ProviderGooglePhotos
	}

	tags := strings.Join(req.Tags, ",")

	g, err := db.CreateGallery(h.db, req.Name, req.ThumbnailURL, req.ExternalURL, provider, tags, sourceCreatedAt)
	if err != nil {
		http.Error(w, `{"error":"could not create gallery"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(g)
}

func (h *Handler) UpdateGalleryTags(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	idStr := r.PathValue("id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Tags []string `json:"tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	tags := strings.Join(req.Tags, ",")

	g, err := db.UpdateGalleryTags(h.db, id, tags)
	if err != nil {
		http.Error(w, `{"error":"gallery not found"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(g)
}

func (h *Handler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	idStr := r.PathValue("id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	role := models.Role(req.Role)
	if role != models.RoleMember && role != models.RoleScribbler && role != models.RoleAdmin {
		http.Error(w, `{"error":"invalid role"}`, http.StatusBadRequest)
		return
	}

	user, err := db.UpdateUserRole(h.db, id, role)
	if err != nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(user)
}

func (h *Handler) DeleteMember(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	idStr := r.PathValue("id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	if id == claims.UserID {
		http.Error(w, `{"error":"Du kannst dich nicht selbst löschen"}`, http.StatusBadRequest)
		return
	}

	avatarFile, err := db.DeleteUser(h.db, id, claims.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR deleting user %d: %v", id, err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	h.deleteAvatarFile(avatarFile)

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteGallery(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)
	if claims.Role != string(models.RoleAdmin) {
		http.Error(w, `{"error":"admin only"}`, http.StatusForbidden)
		return
	}

	idStr := r.PathValue("id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	if err := db.DeleteGallery(h.db, id); err != nil {
		http.Error(w, `{"error":"gallery not found"}`, http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
