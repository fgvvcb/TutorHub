package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tutorhub/identity/internal/handler"
	authmw "tutorhub/identity/internal/middleware"
)

func NewRouter(
	logger *slog.Logger,
	health *handler.HealthHandler,
	users *handler.UserHandler,
	sessions *handler.SessionHandler,
	verifier authmw.TokenVerifier,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(requestLogger(logger))
	r.Use(middleware.Recoverer)

	r.Get("/healthz", health.Health)
	r.Get("/readyz", health.Ready)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", users.Register)
			r.Post("/login", users.Login)
			r.Post("/refresh", sessions.Refresh)

			r.Group(func(r chi.Router) {
				r.Use(authmw.Authenticate(verifier))

				r.Post("/logout", sessions.Logout)
				r.Post("/logout-all", sessions.LogoutAll)
				r.Post("/password/change", sessions.ChangePassword)
			})
		})

		r.Route("/users", func(r chi.Router) {
			r.Use(authmw.Authenticate(verifier))

			r.Get("/me", users.GetProfile)
			r.Patch("/me", users.UpdateProfile)
		})
	})

	return r
}

func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			requestID := middleware.GetReqID(r.Context())

			w.Header().Set("X-Request-ID", requestID)

			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(ww, r)

			logger.Info("http request",
				"request_id", requestID,
				"method", r.Method,
				"route", chi.RouteContext(r.Context()).RoutePattern(),
				"status", ww.Status(),
				"duration_ms", time.Since(start).Milliseconds(),
			)
		})
	}
}
