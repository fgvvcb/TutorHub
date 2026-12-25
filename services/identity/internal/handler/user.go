package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"tutorhub/identity/internal/user"
)

type UserUseCase interface {
	Register(
		ctx context.Context,
		input user.RegisterInput,
	) (*user.Tokens, error)

	Login(
		ctx context.Context,
		input user.LoginInput,
	) (*user.Tokens, error)

	GetProfile(
		ctx context.Context,
		id uuid.UUID,
	) (*user.User, error)

	UpdateProfile(
		ctx context.Context,
		id uuid.UUID,
		input user.UpdateProfileInput,
	) (*user.User, error)
}

type UserHandler struct {
	useCase UserUseCase
}

func NewUserHandler(useCase UserUseCase) *UserHandler {
	return &UserHandler{
		useCase: useCase,
	}
}

type RegisterRequest struct {
	Email       string    `json:"email"`
	Password    string    `json:"password"`
	Role        user.Role `json:"role"`
	DisplayName string    `json:"display_name"`
}

type UserResponse struct {
	ID          uuid.UUID   `json:"id"`
	Email       string      `json:"email"`
	Role        user.Role   `json:"role"`
	Status      user.Status `json:"status"`
	DisplayName string      `json:"display_name"`
	CreatedAt   time.Time   `json:"created_at"`
}

func (h *UserHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req RegisterRequest

	if !readJSON(w, r, &req) {
		return
	}

	tokens, err := h.useCase.Register(
		r.Context(),
		user.RegisterInput{
			Email:       req.Email,
			Password:    req.Password,
			Role:        req.Role,
			DisplayName: req.DisplayName,
		},
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	writeTokens(w, http.StatusCreated, tokens)
}

func handleUserError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, user.ErrEmailAlreadyExists):
		writeError(w, r, 409, "EMAIL_ALREADY_EXISTS", "email already exists")

	case errors.Is(err, user.ErrInvalidEmail):
		writeError(w, r, 400, "INVALID_EMAIL", "invalid email")

	case errors.Is(err, user.ErrInvalidPassword):
		writeError(w, r, 400, "INVALID_PASSWORD",
			"password must contain 12-128 characters")

	case errors.Is(err, user.ErrInvalidRole):
		writeError(w, r, 400, "INVALID_ROLE", "invalid role")

	case errors.Is(err, user.ErrInvalidDisplayName):
		writeError(w, r, 400, "INVALID_DISPLAY_NAME", "invalid display name")

	case errors.Is(err, user.ErrInvalidCredentials):
		writeError(w, r, 401, "INVALID_CREDENTIALS", "invalid email or password")

	case errors.Is(err, user.ErrUserNotFound):
		writeError(w, r, 404, "USER_NOT_FOUND", "user not found")

	case errors.Is(err, user.ErrAccountBlocked):
		writeError(w, r, 403, "ACCOUNT_BLOCKED", "account is blocked")

	case errors.Is(err, user.ErrInvalidTimezone):
		writeError(w, r, 400, "INVALID_TIMEZONE", "invalid timezone")

	case errors.Is(err, user.ErrInvalidLocale):
		writeError(w, r, 400, "INVALID_LOCALE", "invalid locale")

	case errors.Is(err, user.ErrEmptyUpdate):
		writeError(w, r, 400, "EMPTY_UPDATE", "no fields to update")

	case errors.Is(err, user.ErrInvalidRefreshToken),
		errors.Is(err, user.ErrRefreshTokenReused):
		writeError(w, r, 401, "INVALID_REFRESH_TOKEN",
			"invalid or expired refresh token")

	case errors.Is(err, user.ErrPasswordUnchanged):
		writeError(w, r, 400, "PASSWORD_UNCHANGED",
			"new password must be different")

	case errors.Is(err, user.ErrUnavailable):
		writeError(w, r, 503, "SERVICE_UNAVAILABLE",
			"service temporarily unavailable")

	default:
		writeError(w, r, 500, "INTERNAL_ERROR", "internal server error")
	}
}
