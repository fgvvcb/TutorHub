package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"tutorhub/identity/internal/user"
)

type UserUseCase interface {
	Register(
		ctx context.Context,
		input user.RegisterInput,
	) (*user.User, error)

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

	r.Body = http.MaxBytesReader(w, r.Body, 8192)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeError(
			w, r,
			http.StatusBadRequest,
			"INVALID_JSON",
			"invalid request body",
		)

		return
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(
			w, r,
			http.StatusBadRequest,
			"INVALID_JSON",
			"expected a single JSON object",
		)

		return
	}

	input := user.RegisterInput{
		Email:       req.Email,
		Password:    req.Password,
		Role:        req.Role,
		DisplayName: req.DisplayName,
	}

	created, err := h.useCase.Register(r.Context(), input)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	response := UserResponse{
		ID:          created.ID,
		Email:       created.Email,
		Role:        created.Role,
		Status:      created.Status,
		DisplayName: created.DisplayName,
		CreatedAt:   created.CreatedAt,
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *UserHandler) handleError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	switch {
	case errors.Is(err, user.ErrEmailAlreadyExists):
		writeError(
			w, r,
			http.StatusConflict,
			"EMAIL_ALREADY_EXISTS",
			"email already exists",
		)

	case errors.Is(err, user.ErrInvalidEmail):
		writeError(
			w, r,
			http.StatusBadRequest,
			"INVALID_EMAIL",
			"invalid email",
		)

	case errors.Is(err, user.ErrInvalidPassword):
		writeError(
			w, r,
			http.StatusBadRequest,
			"INVALID_PASSWORD",
			"password must contain between 12 and 128 characters",
		)

	case errors.Is(err, user.ErrInvalidRole):
		writeError(
			w, r,
			http.StatusBadRequest,
			"INVALID_ROLE",
			"role must be STUDENT or TUTOR",
		)

	case errors.Is(err, user.ErrInvalidDisplayName):
		writeError(
			w, r,
			http.StatusBadRequest,
			"INVALID_DISPLAY_NAME",
			"invalid display name",
		)

	case errors.Is(err, user.ErrUnavailable):
		writeError(
			w, r,
			http.StatusServiceUnavailable,
			"SERVICE_UNAVAILABLE",
			"service temporarily unavailable",
		)
	case errors.Is(err, user.ErrInvalidCredentials):
		writeError(w, r, 401,
			"INVALID_CREDENTIALS",
			"invalid email or password",
		)

	case errors.Is(err, user.ErrAccountBlocked):
		writeError(w, r, 403,
			"ACCOUNT_BLOCKED",
			"account is blocked",
		)

	case errors.Is(err, user.ErrUserNotFound):
		writeError(w, r, 404,
			"USER_NOT_FOUND",
			"user not found",
		)

	case errors.Is(err, user.ErrInvalidTimezone):
		writeError(w, r, 400,
			"INVALID_TIMEZONE",
			"invalid timezone",
		)

	case errors.Is(err, user.ErrInvalidLocale):
		writeError(w, r, 400,
			"INVALID_LOCALE",
			"invalid locale",
		)

	case errors.Is(err, user.ErrEmptyUpdate):
		writeError(w, r, 400,
			"EMPTY_UPDATE",
			"no fields to update",
		)
	default:
		writeError(
			w, r,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"internal server error",
		)
	}
}
