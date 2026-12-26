package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tutorhub/identity/internal/config"
	"tutorhub/identity/internal/handler"
	authmw "tutorhub/identity/internal/middleware"
	"tutorhub/identity/internal/user"
)

type RouterDeps struct {
	Logger    *slog.Logger
	Health    *handler.HealthHandler
	User      *handler.UserHandler
	Session   *handler.SessionHandler
	Admin     *handler.AdminHandler
	Verifier  authmw.TokenVerifier
	Accounts  authmw.AccountReader
	Limiter   authmw.RateLimiter
	RateLimit config.RateLimitConfig
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(requestLogger(deps.Logger))
	r.Use(middleware.Recoverer)

	r.Get("/healthz", deps.Health.Health)
	r.Get("/readyz", deps.Health.Ready)

	authenticate := authmw.Authenticate(deps.Verifier)

	activeAccount := authmw.RequireActiveAccount(deps.Accounts)

	loginLimit := authmw.RateLimit(
		deps.Limiter,
		deps.Logger,
		"login",
		deps.RateLimit.Login,
	)

	registerLimit := authmw.RateLimit(
		deps.Limiter,
		deps.Logger,
		"register",
		deps.RateLimit.Register,
	)

	refreshLimit := authmw.RateLimit(
		deps.Limiter,
		deps.Logger,
		"refresh",
		deps.RateLimit.Refresh,
	)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.With(registerLimit).
				Post("/register", deps.User.Register)

			r.With(loginLimit).
				Post("/login", deps.User.Login)

			r.With(refreshLimit).
				Post("/refresh", deps.Session.Refresh)

			r.Group(func(r chi.Router) {
				r.Use(authenticate)
				r.Use(activeAccount)

				r.Post("/logout", deps.Session.Logout)
				r.Post("/logout-all", deps.Session.LogoutAll)
				r.Post("/password/change", deps.Session.ChangePassword)
			})
		})

		r.Route("/users", func(r chi.Router) {
			r.Use(authenticate)

			r.Get("/me", deps.User.GetProfile)

			r.With(activeAccount).
				Patch("/me", deps.User.UpdateProfile)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(authenticate)
			r.Use(activeAccount)
			r.Use(authmw.RequireRole(user.RoleAdmin))

			r.Patch("/users/{id}/status", deps.Admin.UpdateStatus)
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
