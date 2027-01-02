package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tutorhub/booking/internal/auth"
	"tutorhub/booking/internal/handler"
	authmw "tutorhub/booking/internal/middleware"
)

type RouterDeps struct {
	Logger       *slog.Logger
	Health       *handler.HealthHandler
	Availability *handler.AvailabilityHandler
	Slots        *handler.SlotsHandler
	Booking      *handler.BookingHandler
	Lifecycle    *handler.LifecycleHandler
	Verifier     authmw.TokenVerifier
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
		r.Route("/availability", func(r chi.Router) {
			r.Get(
				"/tutors/{tutor_id}/slots",
				deps.Slots.GetSlots,
			)

			r.Group(func(r chi.Router) {
				r.Use(authenticate)
				r.Use(authmw.RequireRole(auth.RoleTutor))

				r.Put(
					"/me/rules",
					deps.Availability.ReplaceRules,
				)

				r.Post(
					"/me/exceptions",
					deps.Availability.CreateException,
				)

				r.Delete(
					"/me/exceptions/{id}",
					deps.Availability.DeleteException,
				)
			})
		})

		r.Route("/bookings", func(r chi.Router) {
			r.Use(authenticate)

			r.With(authmw.RequireRole(auth.RoleStudent)).Post("/", deps.Booking.Create)
			r.Get("/", deps.Lifecycle.List)
			r.Get("/{id}", deps.Lifecycle.Get)
			r.Post("/{id}/cancel", deps.Lifecycle.Cancel)

			r.Group(func(r chi.Router) {
				r.Use(authmw.RequireRole(auth.RoleTutor))
				r.Post("/{id}/confirm", deps.Lifecycle.Confirm)
				r.Post("/{id}/reject", deps.Lifecycle.Reject)
			})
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
