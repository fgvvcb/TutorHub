package middleware

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type RateLimiter interface {
	Allow(
		ctx context.Context,
		operation string,
		identifier string,
		limit int,
	) (time.Duration, error)
}

func RateLimit(
	limiter RateLimiter,
	logger *slog.Logger,
	operation string,
	limit int,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				writeError(w, r, 400, "INVALID_CLIENT_ADDRESS")
				return
			}

			retryAfter, err := limiter.Allow(
				r.Context(),
				operation,
				ip,
				limit,
			)

			if err != nil {
				logger.Error("rate limit check failed",
					"operation", operation,
					"request_id", chimiddleware.GetReqID(r.Context()),
					"error", err,
				)

				writeError(w, r, 503, "RATE_LIMIT_UNAVAILABLE")
				return
			}

			if retryAfter > 0 {
				seconds := int64(
					(retryAfter + time.Second - 1) / time.Second,
				)

				w.Header().Set(
					"Retry-After",
					strconv.FormatInt(seconds, 10),
				)

				writeError(w, r, 429, "RATE_LIMIT_EXCEEDED")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
