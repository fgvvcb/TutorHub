package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/identity/internal/auth"
	"tutorhub/identity/internal/user"
)

type contextKey struct{}

type Principal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      user.Role
}

type TokenVerifier interface {
	ParseAccessToken(raw string) (*auth.Claims, error)
}

func Authenticate(
	verifier TokenVerifier,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")

			parts := strings.Fields(header)

			if len(parts) != 2 ||
				!strings.EqualFold(parts[0], "Bearer") {
				writeError(w, r, 401, "UNAUTHORIZED")
				return
			}

			claims, err := verifier.ParseAccessToken(parts[1])
			if err != nil {
				writeError(w, r, 401, "UNAUTHORIZED")
				return
			}

			id, err := uuid.Parse(claims.Subject)
			if err != nil {
				writeError(w, r, 401, "UNAUTHORIZED")
				return
			}

			principal := Principal{
				UserID:    id,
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

func CurrentUser(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(contextKey{}).(Principal)

	return principal, ok
}

func RequireRole(role user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := CurrentUser(r.Context())
			if !ok {
				writeError(w, r, 401, "UNAUTHORIZED")
				return
			}

			if principal.Role != role {
				writeError(w, r, 403, "FORBIDDEN")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeError(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	code string,
) {
	w.Header().Set("Content-Type", "application/json")

	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":       code,
			"message":    http.StatusText(status),
			"request_id": chimiddleware.GetReqID(r.Context()),
			"details":    map[string]any{},
		},
	})
}
