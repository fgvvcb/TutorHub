package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"tutorhub/booking/internal/auth"
	"tutorhub/booking/internal/booking"
	"tutorhub/booking/internal/middleware"
)

type LifecycleUseCase interface {
	Get(context.Context, booking.Participant, uuid.UUID) (booking.Details, error)
	List(context.Context, booking.Participant, int, int) ([]booking.Details, error)
	Apply(context.Context, booking.Change) (booking.Details, error)
}

type LifecycleHandler struct {
	useCase LifecycleUseCase
	tutors  TutorClient
}

func NewLifecycleHandler(useCase LifecycleUseCase, tutors TutorClient) *LifecycleHandler {
	return &LifecycleHandler{useCase: useCase, tutors: tutors}
}

func (h *LifecycleHandler) participant(w http.ResponseWriter, r *http.Request) (booking.Participant, bool) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := middleware.CurrentUser(r.Context())
	if !ok || user.UserID == uuid.Nil {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return booking.Participant{}, false
	}
	p := booking.Participant{UserID: user.UserID}
	switch user.Role {
	case auth.RoleStudent:
		return p, true
	case auth.RoleTutor:
		profile, err := h.tutors.GetOwnProfile(r.Context(), r.Header.Get("Authorization"))
		if err != nil {
			handleAvailabilityError(w, r, err)
			return booking.Participant{}, false
		}
		if profile.ID == uuid.Nil {
			handleBookingError(w, r, booking.ErrUnavailable)
			return booking.Participant{}, false
		}
		p.TutorID = profile.ID
		return p, true
	default:
		writeError(w, r, 403, "FORBIDDEN", "access denied")
		return booking.Participant{}, false
	}
}

func (h *LifecycleHandler) List(w http.ResponseWriter, r *http.Request) {
	p, ok := h.participant(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	limit, offset := 20, 0
	var err error
	if query.Has("limit") {
		limit, err = strconv.Atoi(query.Get("limit"))
	}
	if err == nil && query.Has("offset") {
		offset, err = strconv.Atoi(query.Get("offset"))
	}
	if err != nil || limit < 1 || limit > 100 || offset < 0 {
		writeError(w, r, 400, "INVALID_PAGINATION", "limit must be 1..100 and offset non-negative")
		return
	}
	items, err := h.useCase.List(r.Context(), p, limit, offset)
	if err != nil {
		handleLifecycleError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func readBookingID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || id == uuid.Nil {
		writeError(w, r, 400, "INVALID_BOOKING_ID", "invalid booking id")
		return uuid.Nil, false
	}
	return id, true
}

func (h *LifecycleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := readBookingID(w, r)
	if !ok {
		return
	}
	p, ok := h.participant(w, r)
	if !ok {
		return
	}
	item, err := h.useCase.Get(r.Context(), p, id)
	if err != nil {
		handleLifecycleError(w, r, err)
		return
	}
	writeJSON(w, 200, item)
}

func (h *LifecycleHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	h.change(w, r, booking.StatusConfirmed)
}

func (h *LifecycleHandler) Reject(w http.ResponseWriter, r *http.Request) {
	h.change(w, r, booking.StatusRejected)
}

func (h *LifecycleHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	h.change(w, r, booking.StatusCancelled)
}

func (h *LifecycleHandler) change(w http.ResponseWriter, r *http.Request, target booking.Status) {
	id, ok := readBookingID(w, r)
	if !ok {
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength != 0 && !readJSON(w, r, &body) {
		return
	}
	p, ok := h.participant(w, r)
	if !ok {
		return
	}
	item, err := h.useCase.Apply(r.Context(), booking.Change{
		ID:            id,
		Actor:         p,
		Target:        target,
		Reason:        body.Reason,
		CorrelationID: chimw.GetReqID(r.Context()),
	})
	if err != nil {
		handleLifecycleError(w, r, err)
		return
	}
	writeJSON(w, 200, item)
}

func handleLifecycleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, booking.ErrBookingNotFound):
		writeError(w, r, 404, "BOOKING_NOT_FOUND", "booking not found")
	case errors.Is(err, booking.ErrForbidden):
		writeError(w, r, 403, "FORBIDDEN", "access denied")
	case errors.Is(err, booking.ErrTransition):
		writeError(w, r, 409, "INVALID_BOOKING_TRANSITION", "action unavailable for this status or time")
	case errors.Is(err, booking.ErrReason):
		writeError(w, r, 400, "INVALID_REASON", "reason allowed only for reject or cancel, up to 500 characters")
	default:
		handleBookingError(w, r, err)
	}
}
