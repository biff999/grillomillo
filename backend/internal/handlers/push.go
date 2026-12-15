package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/push"
)

// GetPushConfig tells the frontend whether push is set up and which VAPID key to subscribe with.
func (h *Handler) GetPushConfig(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{
		"enabled":    h.push.Enabled(),
		"public_key": h.push.PublicKey(),
	})
}

type pushSubscriptionRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (h *Handler) SubscribePush(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	if !h.push.Enabled() {
		http.Error(w, `{"error":"push is not configured"}`, http.StatusServiceUnavailable)
		return
	}

	var req pushSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	if len(req.Endpoint) > 2048 || !push.AllowedEndpoint(req.Endpoint) {
		http.Error(w, `{"error":"unsupported push endpoint"}`, http.StatusBadRequest)
		return
	}
	if req.Keys.P256dh == "" || req.Keys.Auth == "" || len(req.Keys.P256dh) > 256 || len(req.Keys.Auth) > 256 {
		http.Error(w, `{"error":"invalid subscription keys"}`, http.StatusBadRequest)
		return
	}

	userAgent := r.UserAgent()
	if len(userAgent) > 255 {
		userAgent = userAgent[:255]
	}

	if err := db.UpsertPushSubscription(h.db, claims.UserID, req.Endpoint, req.Keys.P256dh, req.Keys.Auth, userAgent); err != nil {
		log.Printf("ERROR saving push subscription for user %d: %v", claims.UserID, err)
		http.Error(w, `{"error":"could not save subscription"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (h *Handler) UnsubscribePush(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	var req struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Endpoint == "" {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if err := db.DeletePushSubscription(h.db, claims.UserID, req.Endpoint); err != nil {
		http.Error(w, `{"error":"could not delete subscription"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// SendTestPush sends a notification to all of the caller's devices so they can check the setup.
func (h *Handler) SendTestPush(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserClaimsKey).(*auth.Claims)

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	delivered, err := h.push.SendToUser(ctx, claims.UserID, push.Notification{
		Title: "Grillomillo",
		Body:  "Push-Benachrichtigungen funktionieren auf diesem Gerät. 🔥",
		URL:   "/account",
		Tag:   "test",
	})
	if err != nil {
		http.Error(w, `{"error":"could not send"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]int{"delivered": delivered})
}
