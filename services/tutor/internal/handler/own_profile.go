package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"tutorhub/tutor/internal/middleware"
	"tutorhub/tutor/internal/tutor"
)

type OwnProfileUseCase interface {
	GetOwnProfile(
		ctx context.Context,
		userID uuid.UUID,
	) (*tutor.Profile, error)
}

type OwnProfileHandler struct {
	useCase OwnProfileUseCase
}

func NewOwnProfileHandler(
	useCase OwnProfileUseCase,
) *OwnProfileHandler {
	return &OwnProfileHandler{
		useCase: useCase,
	}
}

func (h *OwnProfileHandler) GetOwnProfile(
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
