package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"tutorhub/tutor/internal/middleware"
	"tutorhub/tutor/internal/tutor"
)

type SubjectUseCase interface {
	ListSubjects(
		ctx context.Context,
	) ([]tutor.Subject, error)

	ReplaceSubjects(
		ctx context.Context,
		userID uuid.UUID,
		subjects []tutor.SubjectInput,
	) error
}

type SubjectHandler struct {
	useCase SubjectUseCase
}

func NewSubjectHandler(useCase SubjectUseCase) *SubjectHandler {
	return &SubjectHandler{
		useCase: useCase,
	}
}

type SubjectResponse struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Name string    `json:"name"`
}

type SubjectListResponse struct {
	Items []SubjectResponse `json:"items"`
}

type TutorSubjectResponse struct {
	SubjectID              uuid.UUID `json:"subject_id"`
	Slug                   string    `json:"slug"`
	Name                   string    `json:"name"`
	PriceMinor             int64     `json:"price_minor"`
	Currency               string    `json:"currency"`
	DefaultDurationMinutes int       `json:"default_duration_minutes"`
}

type ReplaceSubjectsRequest struct {
	Subjects []SubjectRequest `json:"subjects"`
}

type SubjectRequest struct {
	SubjectID              uuid.UUID `json:"subject_id"`
	PriceMinor             *int64    `json:"price_minor"`
	Currency               string    `json:"currency"`
	DefaultDurationMinutes int       `json:"default_duration_minutes"`
}

func (h *SubjectHandler) ListSubjects(
	w http.ResponseWriter,
	r *http.Request,
) {
	subjects, err := h.useCase.ListSubjects(r.Context())
	if err != nil {
		handleSubjectError(w, r, err)
		return
	}

	items := make([]SubjectResponse, 0, len(subjects))

	for _, subject := range subjects {
		items = append(items, SubjectResponse{
			ID:   subject.ID,
			Slug: subject.Slug,
			Name: subject.Name,
		})
	}

	writeJSON(w, http.StatusOK, SubjectListResponse{
		Items: items,
	})
}

func (h *SubjectHandler) ReplaceSubjects(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req ReplaceSubjectsRequest

	if !readJSON(w, r, &req) {
		return
	}

	if req.Subjects == nil {
		writeError(w, r, 400, "INVALID_SUBJECTS",
			"subjects array is required")
		return
	}

	subjects := make([]tutor.SubjectInput, 0, len(req.Subjects))

	for _, subject := range req.Subjects {
		if subject.PriceMinor == nil {
			writeError(w, r, 400, "INVALID_PRICE",
				"price_minor is required")
			return
		}

		subjects = append(subjects, tutor.SubjectInput{
			SubjectID:              subject.SubjectID,
			PriceMinor:             *subject.PriceMinor,
			Currency:               subject.Currency,
			DefaultDurationMinutes: subject.DefaultDurationMinutes,
		})
	}

	err := h.useCase.ReplaceSubjects(
		r.Context(),
		principal.UserID,
		subjects,
	)
	if err != nil {
		handleSubjectError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func tutorSubjectResponses(
	subjects []tutor.TutorSubject,
) []TutorSubjectResponse {
	items := make([]TutorSubjectResponse, 0, len(subjects))

	for _, subject := range subjects {
		items = append(items, TutorSubjectResponse{
			SubjectID:              subject.SubjectID,
			Slug:                   subject.Slug,
			Name:                   subject.Name,
			PriceMinor:             subject.PriceMinor,
			Currency:               subject.Currency,
			DefaultDurationMinutes: subject.DefaultDurationMinutes,
		})
	}

	return items
}

func handleSubjectError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, tutor.ErrInvalidSubject):
		writeError(w, r, 400, "INVALID_SUBJECT",
			"invalid subject")

	case errors.Is(err, tutor.ErrSubjectUnavailable):
		writeError(w, r, 400, "SUBJECT_UNAVAILABLE",
			"subject does not exist or is inactive")

	case errors.Is(err, tutor.ErrDuplicateSubject):
		writeError(w, r, 400, "DUPLICATE_SUBJECT",
			"duplicate subject")

	case errors.Is(err, tutor.ErrInvalidPrice):
		writeError(w, r, 400, "INVALID_PRICE",
			"price must be non-negative")

	case errors.Is(err, tutor.ErrInvalidCurrency):
		writeError(w, r, 400, "INVALID_CURRENCY",
			"unsupported currency")

	case errors.Is(err, tutor.ErrInvalidDuration):
		writeError(w, r, 400, "INVALID_DURATION",
			"lesson duration must be between 15 and 240 minutes")

	default:
		handleTutorError(w, r, err)
	}
}
