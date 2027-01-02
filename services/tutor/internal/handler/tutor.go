package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"tutorhub/tutor/internal/middleware"
	"tutorhub/tutor/internal/tutor"
)

type PublicProfileReader interface {
	GetProfile(ctx context.Context, id uuid.UUID) (*tutor.Profile, error)
}

type TutorUseCase interface {
	GetOwnProfile(ctx context.Context, userID uuid.UUID) (*tutor.Profile, error)

	CreateProfile(
		ctx context.Context,
		userID uuid.UUID,
		input tutor.CreateProfileInput,
	) (*tutor.Profile, error)

	UpdateProfile(
		ctx context.Context,
		userID uuid.UUID,
		input tutor.UpdateProfileInput,
	) (*tutor.Profile, error)

	UpdateStatus(
		ctx context.Context,
		id uuid.UUID,
		status tutor.Status,
	) error
}

type TutorHandler struct {
	useCase TutorUseCase
	public  PublicProfileReader
}

func NewTutorHandler(useCase TutorUseCase, public PublicProfileReader) *TutorHandler {
	return &TutorHandler{
		useCase: useCase,
		public:  public,
	}
}

type CreateProfileRequest struct {
	DisplayName     string  `json:"display_name"`
	Headline        string  `json:"headline"`
	Bio             string  `json:"bio"`
	ExperienceYears int     `json:"experience_years"`
	Timezone        string  `json:"timezone"`
	City            *string `json:"city"`
	OnlineEnabled   bool    `json:"online_enabled"`
	OfflineEnabled  bool    `json:"offline_enabled"`
}

type UpdateProfileRequest struct {
	DisplayName     *string `json:"display_name"`
	Headline        *string `json:"headline"`
	Bio             *string `json:"bio"`
	ExperienceYears *int    `json:"experience_years"`
	Timezone        *string `json:"timezone"`
	City            *string `json:"city"`
	OnlineEnabled   *bool   `json:"online_enabled"`
	OfflineEnabled  *bool   `json:"offline_enabled"`
}

type UpdateStatusRequest struct {
	Status tutor.Status `json:"status"`
}

type ProfileResponse struct {
	ID              uuid.UUID `json:"id"`
	DisplayName     string    `json:"display_name"`
	Headline        string    `json:"headline"`
	Bio             string    `json:"bio"`
	ExperienceYears int       `json:"experience_years"`
	Timezone        string    `json:"timezone"`
	City            *string   `json:"city"`
	OnlineEnabled   bool      `json:"online_enabled"`
	OfflineEnabled  bool      `json:"offline_enabled"`
	Rating          float64   `json:"rating"`
	ReviewsCount    int       `json:"reviews_count"`
}

type PublicProfileResponse struct {
	ProfileResponse
	Subjects []TutorSubjectResponse `json:"subjects"`
}

func (h *TutorHandler) CreateProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req CreateProfileRequest

	if !readJSON(w, r, &req) {
		return
	}

	profile, err := h.useCase.CreateProfile(
		r.Context(),
		principal.UserID,
		tutor.CreateProfileInput{
			DisplayName:     req.DisplayName,
			Headline:        req.Headline,
			Bio:             req.Bio,
			ExperienceYears: req.ExperienceYears,
			Timezone:        req.Timezone,
			City:            req.City,
			OnlineEnabled:   req.OnlineEnabled,
			OfflineEnabled:  req.OfflineEnabled,
		},
	)
	if err != nil {
		handleTutorError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, profileResponse(profile))
}

func (h *TutorHandler) GetProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, 400, "INVALID_ID", "invalid tutor ID")
		return
	}

	profile, err := h.public.GetProfile(r.Context(), id)
	if err != nil {
		handleTutorError(w, r, err)
		return
	}

	response := PublicProfileResponse{
		ProfileResponse: profileResponse(profile),
		Subjects:        tutorSubjectResponses(profile.Subjects),
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *TutorHandler) UpdateProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req UpdateProfileRequest

	if !readJSON(w, r, &req) {
		return
	}

	profile, err := h.useCase.UpdateProfile(
		r.Context(),
		principal.UserID,
		tutor.UpdateProfileInput{
			DisplayName:     req.DisplayName,
			Headline:        req.Headline,
			Bio:             req.Bio,
			ExperienceYears: req.ExperienceYears,
			Timezone:        req.Timezone,
			City:            req.City,
			OnlineEnabled:   req.OnlineEnabled,
			OfflineEnabled:  req.OfflineEnabled,
		},
	)
	if err != nil {
		handleTutorError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, profileResponse(profile))
}

func (h *TutorHandler) UpdateStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, 400, "INVALID_ID", "invalid tutor ID")
		return
	}

	var req UpdateStatusRequest

	if !readJSON(w, r, &req) {
		return
	}

	err = h.useCase.UpdateStatus(r.Context(), id, req.Status)
	if err != nil {
		handleTutorError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func profileResponse(profile *tutor.Profile) ProfileResponse {
	return ProfileResponse{
		ID:              profile.ID,
		DisplayName:     profile.DisplayName,
		Headline:        profile.Headline,
		Bio:             profile.Bio,
		ExperienceYears: profile.ExperienceYears,
		Timezone:        profile.Timezone,
		City:            profile.City,
		OnlineEnabled:   profile.OnlineEnabled,
		OfflineEnabled:  profile.OfflineEnabled,
		Rating:          profile.Rating,
		ReviewsCount:    profile.ReviewsCount,
	}
}

func handleTutorError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, tutor.ErrProfileNotFound):
		writeError(w, r, 404, "PROFILE_NOT_FOUND",
			"tutor profile not found")

	case errors.Is(err, tutor.ErrProfileExists):
		writeError(w, r, 409, "PROFILE_ALREADY_EXISTS",
			"tutor profile already exists")

	case errors.Is(err, tutor.ErrInvalidProfile):
		writeError(w, r, 400, "INVALID_PROFILE",
			"invalid tutor profile")

	case errors.Is(err, tutor.ErrInvalidTimezone):
		writeError(w, r, 400, "INVALID_TIMEZONE",
			"invalid timezone")

	case errors.Is(err, tutor.ErrInvalidFormat):
		writeError(w, r, 400, "INVALID_LESSON_FORMAT",
			"invalid lesson format")

	case errors.Is(err, tutor.ErrInvalidStatus):
		writeError(w, r, 400, "INVALID_STATUS",
			"invalid tutor status")

	case errors.Is(err, tutor.ErrEmptyUpdate):
		writeError(w, r, 400, "EMPTY_UPDATE",
			"no fields to update")

	case errors.Is(err, tutor.ErrConflict):
		writeError(w, r, 409, "PROFILE_CONFLICT",
			"profile was modified concurrently")

	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, r, 503, "SERVICE_UNAVAILABLE",
			"service temporarily unavailable")

	default:
		slog.ErrorContext(r.Context(),
			"tutor request failed",
			"error", err,
		)

		writeError(w, r, 500, "INTERNAL_ERROR",
			"internal server error")
	}
}

func (h *TutorHandler) GetOwnProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	profile, err := h.useCase.GetOwnProfile(
		r.Context(),
		principal.UserID,
	)
	if err != nil {
		handleTutorError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, http.StatusOK, profileResponse(profile))
}
