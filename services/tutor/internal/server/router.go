package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tutorhub/tutor/internal/auth"
	"tutorhub/tutor/internal/handler"
	authmw "tutorhub/tutor/internal/middleware"
)

type RouterDeps struct {
	Logger     *slog.Logger
	Health     *handler.HealthHandler
	Tutor      *handler.TutorHandler
	Subject    *handler.SubjectHandler
	Search     *handler.SearchHandler
	OwnProfile *handler.OwnProfileHandler
	Verifier   authmw.TokenVerifier
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(requestLogger(deps.Logger))
	r.Use(middleware.Recoverer)

	r.Get("/healthz", deps.Health.Health)
	r.Get("/readyz", deps.Health.Ready)

	authenticate := authmw.Authenticate(deps.Verifier)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/subjects", deps.Subject.ListSubjects)

		r.Get("/tutors", deps.Search.Search)

		r.Route("/tutors", func(r chi.Router) {
			r.Get("/{id}", deps.Tutor.GetProfile)

			r.Group(func(r chi.Router) {
				r.Use(authenticate)
				r.Use(authmw.RequireRole(auth.RoleTutor))

				r.Get("/me/profile", deps.OwnProfile.GetOwnProfile)
				r.Post("/me/profile", deps.Tutor.CreateProfile)
				r.Patch("/me/profile", deps.Tutor.UpdateProfile)

				r.Put("/me/subjects", deps.Subject.ReplaceSubjects)
			})
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(authenticate)
			r.Use(authmw.RequireRole(auth.RoleAdmin))

			r.Patch("/tutors/{id}/status", deps.Tutor.UpdateStatus)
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
