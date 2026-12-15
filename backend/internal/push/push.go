// Package push sends Web Push notifications to the devices members enabled in their account.
package push

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/biff999/grillomillo/backend/internal/db"
)

// Notification is the payload the service worker (frontend/public/push-handler.js) displays.
type Notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url,omitempty"` // path inside the app to open on tap
	Tag   string `json:"tag,omitempty"` // a newer notification with the same tag replaces the older one
}

type Sender struct {
	db         *sql.DB
	publicKey  string
	privateKey string
	subject    string
	client     *http.Client
}

// NewSender returns a sender; without VAPID keys it is disabled and sends nothing.
func NewSender(database *sql.DB, publicKey, privateKey, subject string) *Sender {
	return &Sender{
		db:         database,
		publicKey:  publicKey,
		privateKey: privateKey,
		// webpush-go adds "mailto:" itself unless the subject is an https URL.
		subject: strings.TrimPrefix(subject, "mailto:"),
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *Sender) Enabled() bool {
	return s != nil && s.publicKey != "" && s.privateKey != "" && s.subject != ""
}

func (s *Sender) PublicKey() string {
	if !s.Enabled() {
		return ""
	}
	return s.publicKey
}

// SendToUser delivers n to every device the user subscribed and returns how many accepted it.
// Subscriptions the push service reports as expired are deleted.
func (s *Sender) SendToUser(ctx context.Context, userID int, n Notification) (int, error) {
	if !s.Enabled() {
		return 0, nil
	}

	subs, err := db.GetPushSubscriptionsForUser(s.db, userID)
	if err != nil {
		return 0, err
	}
	if len(subs) == 0 {
		return 0, nil
	}

	payload, err := json.Marshal(n)
	if err != nil {
		return 0, err
	}

	delivered := 0
	for _, sub := range subs {
		if err := s.send(ctx, sub, payload); err != nil {
			log.Printf("ERROR sending push to user %d (subscription %d): %v", userID, sub.ID, err)
			continue
		}
		delivered++
	}
	return delivered, nil
}

func (s *Sender) send(ctx context.Context, sub db.PushSubscription, payload []byte) error {
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		HTTPClient:      s.client,
		Subscriber:      s.subject,
		VAPIDPublicKey:  s.publicKey,
		VAPIDPrivateKey: s.privateKey,
		TTL:             24 * 60 * 60,
		Urgency:         webpush.UrgencyNormal,
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		// The browser unsubscribed or the app was removed from the device.
		if err := db.DeletePushSubscriptionByID(s.db, sub.ID); err != nil {
			return fmt.Errorf("subscription expired, delete failed: %w", err)
		}
		log.Printf("removed expired push subscription %d of user %d", sub.ID, sub.UserID)
		return fmt.Errorf("subscription expired")
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("push service answered %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}

// Push services the browsers use. The server POSTs to whatever endpoint a member
// submits, so only these hosts are accepted.
var allowedHostSuffixes = []string{
	".googleapis.com",            // Chrome, Edge on Android, most Chromium browsers
	".push.apple.com",            // Safari on iOS, iPadOS and macOS
	".push.services.mozilla.com", // Firefox
	".notify.windows.com",        // Edge on Windows
}

// AllowedEndpoint reports whether endpoint is an https URL of a known push service.
func AllowedEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	host := "." + strings.ToLower(u.Hostname())
	for _, suffix := range allowedHostSuffixes {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}
