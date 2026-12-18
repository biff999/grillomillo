package middleware

import (
	"context"
	"net/http"

	"github.com/biff999/grillomillo/backend/internal/auth"
)

type contextKey string

const UserClaimsKey contextKey = "claims"

// Auth requires a valid session cookie. The cookie is SameSite=Strict, so
// cross-site requests never carry it, which protects against CSRF.
func Auth(tokenService *auth.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(auth.CookieName)
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			claims, err := tokenService.Validate(cookie.Value)
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
