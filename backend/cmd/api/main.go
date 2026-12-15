package main

import (
	"log"
	"net/http"
	"os"

	"github.com/biff999/grillomillo/backend/internal/auth"
	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/handlers"
	"github.com/biff999/grillomillo/backend/internal/middleware"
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

	mux := http.NewServeMux()

	h := handlers.New(database, tokenService)

	// Public routes
	mux.HandleFunc("POST /api/auth/login", h.Login)

	// Protected routes
	protected := middleware.Auth(tokenService)
	mux.Handle("GET /api/auth/me", protected(http.HandlerFunc(h.Me)))
	mux.Handle("POST /api/auth/invite", protected(http.HandlerFunc(h.InviteUser)))
	mux.Handle("GET /api/members", protected(http.HandlerFunc(h.ListMembers)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, middleware.CORS(mux)); err != nil {
		log.Fatal(err)
	}
}
