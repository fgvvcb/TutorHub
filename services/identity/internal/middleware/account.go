package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"tutorhub/identity/internal/user"
)

type AccountReader interface {
	GetProfile(
		ctx context.Context,
		id uuid.UUID,
	) (*user.User, error)
}

func RequireActiveAccount(
	accounts AccountReader,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := CurrentUser(r.Context())
			if !ok {
				writeError(w, r, 401, "UNAUTHORIZED")
				return
			}

			account, err := accounts.GetProfile(
				r.Context(),
				principal.UserID,
			)

			switch {
			case errors.Is(err, user.ErrAccountBlocked):
				writeError(w, r, 403, "ACCOUNT_BLOCKED")
				return

			case errors.Is(err, user.ErrUserNotFound):
				writeError(w, r, 401, "UNAUTHORIZED")
				return

			case err != nil:
				writeError(w, r, 503, "ACCOUNT_UNAVAILABLE")
				return
			}

			if account.Role != principal.Role {
				writeError(w, r, 401, "TOKEN_ROLE_OUTDATED")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
