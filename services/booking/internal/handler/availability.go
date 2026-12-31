package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"tutorhub/booking/internal/availability"
)

type AvailabilityUseCase interface {
	ReplaceRules(
		ctx context.Context,
		profile availability.TutorProfile,
		inputs []availability.RuleInput,
	) error

	CreateException(
		ctx context.Context,
		tutorID uuid.UUID,
		input availability.CreateExceptionInput,
	) (*availability.Exception, error)

	DeleteException(
		ctx context.Context,
		tutorID uuid.UUID,
		exceptionID uuid.UUID,
	) error
}

type TutorClient interface {
	GetOwnProfile(
		ctx context.Context,
		authorization string,
	) (availability.TutorProfile, error)
}

type AvailabilityHandler struct {
	useCase AvailabilityUseCase
	tutors  TutorClient
}

func NewAvailabilityHandler(
	useCase AvailabilityUseCase,
	tutors TutorClient,
) *AvailabilityHandler {
	return &AvailabilityHandler{
		useCase: useCase,
		tutors:  tutors,
	}
}

type ReplaceRulesRequest struct {
	Rules []RuleRequest `json:"rules"`
}

type RuleRequest struct {
	Weekday    int     `json:"weekday"`
	LocalStart string  `json:"local_start"`
	LocalEnd   string  `json:"local_end"`
	ValidFrom  string  `json:"valid_from"`
	ValidUntil *string `json:"valid_until"`
}

type CreateExceptionRequest struct {
	StartsAt time.Time                  `json:"starts_at"`
	EndsAt   time.Time                  `json:"ends_at"`
	Kind     availability.ExceptionKind `json:"kind"`
}

type ExceptionResponse struct {
	ID       uuid.UUID                  `json:"id"`
	StartsAt time.Time                  `json:"starts_at"`
	EndsAt   time.Time                  `json:"ends_at"`
	Kind     availability.ExceptionKind `json:"kind"`
}

func (h *AvailabilityHandler) ReplaceRules(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req ReplaceRulesRequest

	if !readJSON(w, r, &req) {
		return
	}

	if req.Rules == nil {
		writeError(w, r, 400, "INVALID_RULES",
			"rules array is required")
		return
	}

	profile, err := h.tutors.GetOwnProfile(
		r.Context(),
		r.Header.Get("Authorization"),
	)
	if err != nil {
		handleAvailabilityError(w, r, err)
		return
	}

	rules := make([]availability.RuleInput, 0, len(req.Rules))

	for _, rule := range req.Rules {
		rules = append(rules, availability.RuleInput{
			Weekday:    rule.Weekday,
			LocalStart: rule.LocalStart,
			LocalEnd:   rule.LocalEnd,
			ValidFrom:  rule.ValidFrom,
			ValidUntil: rule.ValidUntil,
		})
	}

	err = h.useCase.ReplaceRules(
		r.Context(),
		profile,
		rules,
	)
	if err != nil {
		handleAvailabilityError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AvailabilityHandler) CreateException(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateExceptionRequest

	if !readJSON(w, r, &req) {
		return
	}

	profile, err := h.tutors.GetOwnProfile(
		r.Context(),
		r.Header.Get("Authorization"),
	)
	if err != nil {
		handleAvailabilityError(w, r, err)
		return
	}

	exception, err := h.useCase.CreateException(
		r.Context(),
		profile.ID,
		availability.CreateExceptionInput{
			StartsAt: req.StartsAt,
			EndsAt:   req.EndsAt,
			Kind:     req.Kind,
		},
	)
	if err != nil {
		handleAvailabilityError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, ExceptionResponse{
		ID:       exception.ID,
		StartsAt: exception.StartsAt,
		EndsAt:   exception.EndsAt,
		Kind:     exception.Kind,
	})
}

func (h *AvailabilityHandler) DeleteException(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, 400, "INVALID_ID", "invalid exception ID")
		return
	}

	profile, err := h.tutors.GetOwnProfile(
		r.Context(),
		r.Header.Get("Authorization"),
	)
	if err != nil {
		handleAvailabilityError(w, r, err)
		return
	}

	err = h.useCase.DeleteException(
		r.Context(),
		profile.ID,
		id,
	)
	if err != nil {
		handleAvailabilityError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleAvailabilityError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, availability.ErrTutorNotFound):
		writeError(w, r, 404, "TUTOR_NOT_FOUND",
			"tutor profile not found")

	case errors.Is(err, availability.ErrInvalidWeekday):
		writeError(w, r, 400, "INVALID_WEEKDAY",
			"weekday must be between 1 and 7")

	case errors.Is(err, availability.ErrInvalidTime):
		writeError(w, r, 400, "INVALID_TIME",
			"expected local time in HH:MM format")

	case errors.Is(err, availability.ErrInvalidDate):
		writeError(w, r, 400, "INVALID_DATE",
			"invalid date range")

	case errors.Is(err, availability.ErrInvalidTimezone):
		writeError(w, r, 400, "INVALID_TIMEZONE",
			"invalid timezone")

	case errors.Is(err, availability.ErrInvalidInterval):
		writeError(w, r, 400, "INVALID_INTERVAL",
			"start must precede end")

	case errors.Is(err, availability.ErrOverlappingRules):
		writeError(w, r, 400, "OVERLAPPING_RULES",
			"availability rules overlap")

	case errors.Is(err, availability.ErrInvalidExceptionKind):
		writeError(w, r, 400, "INVALID_EXCEPTION_KIND",
			"expected AVAILABLE or UNAVAILABLE")

	case errors.Is(err, availability.ErrExceptionNotFound):
		writeError(w, r, 404, "EXCEPTION_NOT_FOUND",
			"availability exception not found")

	case errors.Is(err, availability.ErrExceptionExists):
		writeError(w, r, 409, "EXCEPTION_ALREADY_EXISTS",
			"availability exception already exists")

	case errors.Is(err, availability.ErrUnauthorized):
		writeError(w, r, 401, "UNAUTHORIZED",
			"unauthorized")

	case errors.Is(err, availability.ErrForbidden):
		writeError(w, r, 403, "FORBIDDEN",
			"access denied")

	case errors.Is(err, availability.ErrUnavailable),
		errors.Is(err, context.DeadlineExceeded):
		writeError(w, r, 503, "SERVICE_UNAVAILABLE",
			"service temporarily unavailable")

	default:
		slog.ErrorContext(r.Context(),
			"availability request failed",
			"error", err,
		)

		writeError(w, r, 500, "INTERNAL_ERROR",
			"internal server error")
	}
}
