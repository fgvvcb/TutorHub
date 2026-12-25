package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"tutorhub/identity/internal/middleware"
	"tutorhub/identity/internal/user"
)

type SessionUseCase interface {
	Refresh(
		ctx context.Context,
		raw string,
	) (*user.Tokens, error)

	Logout(
		ctx context.Context,
		userID uuid.UUID,
		familyID uuid.UUID,
	) error

	LogoutAll(
		ctx context.Context,
		userID uuid.UUID,
	) error

	ChangePassword(
		ctx context.Context,
		userID uuid.UUID,
		input user.ChangePasswordInput,
	) error
}

type SessionHandler struct {
	useCase SessionUseCase
}

func NewSessionHandler(useCase SessionUseCase) *SessionHandler {
	return &SessionHandler{
		useCase: useCase,
	}
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *SessionHandler) Refresh(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req RefreshRequest

	if !readJSON(w, r, &req) {
		return
	}

	tokens, err := h.useCase.Refresh(
		r.Context(),
		req.RefreshToken,
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	writeTokens(w, http.StatusOK, tokens)
}

func (h *SessionHandler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	err := h.useCase.Logout(
		r.Context(),
		principal.UserID,
		principal.SessionID,
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SessionHandler) LogoutAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	err := h.useCase.LogoutAll(
		r.Context(),
		principal.UserID,
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SessionHandler) ChangePassword(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req ChangePasswordRequest

	if !readJSON(w, r, &req) {
		return
	}

	err := h.useCase.ChangePassword(
		r.Context(),
		principal.UserID,
		user.ChangePasswordInput{
			CurrentPassword: req.CurrentPassword,
			NewPassword:     req.NewPassword,
		},
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
