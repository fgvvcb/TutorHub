package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"tutorhub/booking/internal/availability"
)

type SlotsUseCase interface {
	GetSlots(
		ctx context.Context,
		input availability.SlotInput,
	) (*availability.SlotResult, error)
}

type SlotsHandler struct {
	useCase SlotsUseCase
}

func NewSlotsHandler(useCase SlotsUseCase) *SlotsHandler {
	return &SlotsHandler{
		useCase: useCase,
	}
}

type SlotResponse struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

type SlotsResponse struct {
	TutorID         uuid.UUID      `json:"tutor_id"`
	DurationMinutes int            `json:"duration_minutes"`
	Items           []SlotResponse `json:"items"`
}

func (h *SlotsHandler) GetSlots(
	w http.ResponseWriter,
	r *http.Request,
) {
	tutorID, err := uuid.Parse(chi.URLParam(r, "tutor_id"))
	if err != nil || tutorID == uuid.Nil {
		writeError(w, r, 400, "INVALID_TUTOR_ID",
			"invalid tutor ID")
		return
	}

	query := r.URL.Query()

	from, err := time.Parse(
		time.RFC3339,
		query.Get("from"),
	)
	if err != nil {
		writeError(w, r, 400, "INVALID_FROM",
			"from must be an RFC3339 timestamp")
		return
	}

	to, err := time.Parse(
		time.RFC3339,
		query.Get("to"),
	)
	if err != nil {
		writeError(w, r, 400, "INVALID_TO",
			"to must be an RFC3339 timestamp")
		return
	}

	duration := availability.DefaultDurationMinutes

	if query.Has("duration_minutes") {
		duration, err = strconv.Atoi(query.Get("duration_minutes"))

		if err != nil || duration <= 0 {
			writeError(w, r, 400, "INVALID_DURATION",
				"invalid lesson duration")
			return
		}
	}

	result, err := h.useCase.GetSlots(
		r.Context(),
		availability.SlotInput{
			TutorID:         tutorID,
			From:            from,
			To:              to,
			DurationMinutes: duration,
		},
	)
	if err != nil {
		handleSlotsError(w, r, err)
		return
	}

	items := make([]SlotResponse, 0, len(result.Items))

	for _, slot := range result.Items {
		items = append(items, SlotResponse{
			StartsAt: slot.StartsAt,
			EndsAt:   slot.EndsAt,
		})
	}

	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, http.StatusOK, SlotsResponse{
		TutorID:         result.TutorID,
		DurationMinutes: result.DurationMinutes,
		Items:           items,
	})
}

func handleSlotsError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, availability.ErrInvalidSearchRange):
		writeError(w, r, 400, "INVALID_SEARCH_RANGE",
			"from must precede to")

	case errors.Is(err, availability.ErrSearchRangeTooLarge):
		writeError(w, r, 400, "SEARCH_RANGE_TOO_LARGE",
			"search range cannot exceed 31 days")

	case errors.Is(err, availability.ErrInvalidDuration):
		writeError(w, r, 400, "INVALID_DURATION",
			"duration must be between 15 and 240 minutes")

	default:
		handleAvailabilityError(w, r, err)
	}
}
