package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/booking/internal/booking"
	"tutorhub/booking/internal/middleware"
)

type BookingUseCase interface {
	Create(
		ctx context.Context,
		input booking.CreateInput,
	) (*booking.CreateResult, error)
}

type BookingHandler struct {
	useCase BookingUseCase
}

func NewBookingHandler(useCase BookingUseCase) *BookingHandler {
	return &BookingHandler{
		useCase: useCase,
	}
}

type CreateBookingRequest struct {
	TutorID         uuid.UUID `json:"tutor_id"`
	SubjectID       uuid.UUID `json:"subject_id"`
	StartsAt        time.Time `json:"starts_at"`
	DurationMinutes int       `json:"duration_minutes"`
}

func (h *BookingHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req CreateBookingRequest

	if !readJSON(w, r, &req) {
		return
	}

	result, err := h.useCase.Create(
		r.Context(),
		booking.CreateInput{
			StudentID:       principal.UserID,
			TutorID:         req.TutorID,
			SubjectID:       req.SubjectID,
			StartsAt:        req.StartsAt,
			DurationMinutes: req.DurationMinutes,
			IdempotencyKey:  r.Header.Get("Idempotency-Key"),
			CorrelationID:   chimw.GetReqID(r.Context()),
		},
	)
	if err != nil {
		handleBookingError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if result.Replayed {
		w.Header().Set("Idempotency-Replayed", "true")
	}

	w.WriteHeader(result.StatusCode)

	_, _ = w.Write(result.Body)
}

func handleBookingError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, booking.ErrInvalidBooking):
		writeError(w, r, 400, "INVALID_BOOKING",
			"invalid booking data")

	case errors.Is(err, booking.ErrInvalidDuration):
		writeError(w, r, 400, "INVALID_DURATION",
			"duration does not match the tutor offer")

	case errors.Is(err, booking.ErrInvalidStartTime):
		writeError(w, r, 400, "INVALID_START_TIME",
			"start time must align with a 15-minute slot")

	case errors.Is(err, booking.ErrStartTooSoon):
		writeError(w, r, 400, "BOOKING_START_TOO_SOON",
			"booking start time is too soon")

	case errors.Is(err, booking.ErrTutorNotFound):
		writeError(w, r, 404, "TUTOR_NOT_FOUND",
			"tutor not found")

	case errors.Is(err, booking.ErrSubjectNotFound):
		writeError(w, r, 400, "SUBJECT_NOT_OFFERED",
			"tutor does not offer this subject")

	case errors.Is(err, booking.ErrTimeConflict):
		writeError(w, r, 409, "BOOKING_TIME_CONFLICT",
			"selected time is no longer available")

	case errors.Is(err, booking.ErrInvalidIdempotencyKey):
		writeError(w, r, 400, "INVALID_IDEMPOTENCY_KEY",
			"valid Idempotency-Key header is required")

	case errors.Is(err, booking.ErrIdempotencyKeyReused):
		writeError(w, r, 409, "IDEMPOTENCY_KEY_REUSED",
			"idempotency key was used with another request")

	case errors.Is(err, booking.ErrRateLimit):
		w.Header().Set("Retry-After", "60")

		writeError(w, r, 429, "RATE_LIMIT_EXCEEDED",
			"too many booking requests")

	case errors.Is(err, booking.ErrUnavailable),
		errors.Is(err, context.DeadlineExceeded):
		writeError(w, r, 503, "SERVICE_UNAVAILABLE",
			"service temporarily unavailable")

	default:
		slog.ErrorContext(
			r.Context(),
			"booking request failed",
			"error", err,
		)

		writeError(w, r, 500, "INTERNAL_ERROR",
			"internal server error")
	}
}
