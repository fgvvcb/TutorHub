package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/tutor/internal/auth"
)

type TokenVerifier interface {
	ParseAccessToken(raw string) (*auth.Claims, error)
}

type Principal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      auth.Role
}

type contextKey struct{}

func Authenticate(
	verifier TokenVerifier,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			parts := strings.Fields(header)

			if len(parts) != 2 ||
				!strings.EqualFold(parts[0], "Bearer") {
				unauthorized(w, r)
				return
			}

			claims, err := verifier.ParseAccessToken(parts[1])
			if err != nil {
				unauthorized(w, r)
				return
			}

			userID, err := uuid.Parse(claims.Subject)
			if err != nil {
				unauthorized(w, r)
				return
			}

			principal := Principal{
				UserID:    userID,
				SessionID: claims.SessionID,
				Role:      claims.Role,
			}

			ctx := context.WithValue(
				r.Context(),
				contextKey{},
				principal,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := CurrentUser(r.Context())
			if !ok {
				unauthorized(w, r)
				return
			}

			if principal.Role != role {
				writeError(w, r, 403, "FORBIDDEN", "access denied")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func CurrentUser(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(contextKey{}).(Principal)

	return principal, ok
}

func unauthorized(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", "Bearer")

	writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
}

func writeError(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	code string,
	message string,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":       code,
			"message":    message,
			"request_id": chimw.GetReqID(r.Context()),
			"details":    map[string]any{},
		},
	})
}
