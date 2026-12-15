package main

import (
	"log"
	"net/http"
	"os"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
	"github.com/biff999/grillomillo/backend/internal/handlers"
	"github.com/biff999/grillomillo/backend/internal/middleware"
	"github.com/biff999/grillomillo/backend/internal/scheduler"
)

func main() {
	database, err := db.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	if err := db.SeedAdmin(database, os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD")); err != nil {
		log.Fatalf("failed to seed admin: %v", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	tokenService := auth.NewTokenService(jwtSecret)

	emailSender := email.NewSender(email.Config{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		User:     os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     os.Getenv("SMTP_FROM"),
	})

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}

	scheduler.StartEventReminders(database, emailSender)
	scheduler.StartBirthdaySync(database, emailSender)

	mux := http.NewServeMux()

	h := handlers.New(database, tokenService, emailSender, baseURL, dataDir)

	// Serve cached thumbnails
	mux.Handle("GET /api/thumbnails/", http.StripPrefix("/api/thumbnails/", http.FileServer(http.Dir(dataDir+"/thumbnails"))))

	// Public routes
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("POST /api/auth/setup", h.SetupAccount)
	mux.HandleFunc("POST /api/auth/forgot-password", h.ForgotPassword)
	mux.HandleFunc("POST /api/auth/reset-password", h.ResetPassword)

	// Protected routes
	protected := middleware.Auth(tokenService)
	mux.Handle("GET /api/auth/me", protected(http.HandlerFunc(h.Me)))
	mux.Handle("PUT /api/auth/me", protected(http.HandlerFunc(h.UpdateMe)))
	mux.Handle("POST /api/auth/invite", protected(http.HandlerFunc(h.InviteUser)))
	mux.Handle("GET /api/members", protected(http.HandlerFunc(h.ListMembers)))
	mux.Handle("PUT /api/members/{id}/role", protected(http.HandlerFunc(h.UpdateMemberRole)))
	mux.Handle("GET /api/galleries", protected(http.HandlerFunc(h.ListGalleries)))
	mux.Handle("POST /api/galleries", protected(http.HandlerFunc(h.CreateGallery)))
	mux.Handle("POST /api/galleries/fetch-metadata", protected(http.HandlerFunc(h.FetchGalleryMetadata)))
	mux.Handle("PUT /api/galleries/{id}/tags", protected(http.HandlerFunc(h.UpdateGalleryTags)))
	mux.Handle("DELETE /api/galleries/{id}", protected(http.HandlerFunc(h.DeleteGallery)))
	mux.Handle("GET /api/tastings", protected(http.HandlerFunc(h.ListTastings)))
	mux.Handle("POST /api/tastings", protected(http.HandlerFunc(h.CreateTasting)))
	mux.Handle("GET /api/tastings/{id}", protected(http.HandlerFunc(h.GetTasting)))
	mux.Handle("POST /api/tastings/{id}/items", protected(http.HandlerFunc(h.AddTastingItem)))
	mux.Handle("DELETE /api/tastings/{id}/items/{itemId}", protected(http.HandlerFunc(h.RemoveTastingItem)))
	mux.Handle("POST /api/tastings/{id}/join", protected(http.HandlerFunc(h.JoinTasting)))
	mux.Handle("PUT /api/tastings/{id}/votes", protected(http.HandlerFunc(h.SubmitVote)))
	mux.Handle("GET /api/events", protected(http.HandlerFunc(h.ListEvents)))
	mux.Handle("POST /api/events", protected(http.HandlerFunc(h.CreateEvent)))
	mux.Handle("PUT /api/events/{id}", protected(http.HandlerFunc(h.UpdateEvent)))
	mux.Handle("DELETE /api/events/{id}", protected(http.HandlerFunc(h.DeleteEvent)))
	mux.Handle("PUT /api/events/{id}/respond", protected(http.HandlerFunc(h.RespondToEvent)))
	mux.Handle("GET /api/events/{id}/ical", protected(http.HandlerFunc(h.ExportIcal)))
	mux.Handle("GET /api/rules", protected(http.HandlerFunc(h.GetRules)))
	mux.Handle("PUT /api/rules", protected(http.HandlerFunc(h.UpdateRules)))
	mux.Handle("GET /api/notifications/preferences", protected(http.HandlerFunc(h.GetNotificationPreferences)))
	mux.Handle("PUT /api/notifications/preferences", protected(http.HandlerFunc(h.UpdateNotificationPreferences)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, middleware.Logging(middleware.Security(middleware.CORS(mux)))); err != nil {
		log.Fatal(err)
	}
}
