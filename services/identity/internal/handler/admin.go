package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"tutorhub/identity/internal/middleware"
	"tutorhub/identity/internal/user"
)

type AdminUseCase interface {
	UpdateStatus(
		ctx context.Context,
		adminID uuid.UUID,
		targetID uuid.UUID,
		status user.Status,
	) error
}

type AdminHandler struct {
	useCase AdminUseCase
}

func NewAdminHandler(useCase AdminUseCase) *AdminHandler {
	return &AdminHandler{
		useCase: useCase,
	}
}

type UpdateStatusRequest struct {
	Status user.Status `json:"status"`
}

func (h *AdminHandler) UpdateStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, 400, "INVALID_USER_ID", "invalid user ID")
		return
	}

	var req UpdateStatusRequest

	if !readJSON(w, r, &req) {
		return
	}

	err = h.useCase.UpdateStatus(
		r.Context(),
		principal.UserID,
		id,
		req.Status,
	)

	switch {
	case errors.Is(err, user.ErrInvalidStatus):
		writeError(
			w, r, 400,
			"INVALID_STATUS",
			"status must be ACTIVE or BLOCKED",
		)
		return

	case errors.Is(err, user.ErrSelfBlock):
		writeError(
			w, r, 403,
			"SELF_STATUS_CHANGE_FORBIDDEN",
			"cannot change own account status",
		)
		return

	case errors.Is(err, user.ErrForbidden):
		writeError(
			w, r, 403,
			"FORBIDDEN",
			"operation forbidden",
		)
		return

	case err != nil:
		handleUserError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
