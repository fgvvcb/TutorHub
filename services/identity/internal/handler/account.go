package handler

import (
	"net/http"

	"tutorhub/identity/internal/middleware"
	"tutorhub/identity/internal/user"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken     string `json:"access_token"`
	AccessExpiresIn int64  `json:"access_expires_in"`
	RefreshToken    string `json:"refresh_token"`
}

type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name"`
	Timezone    *string `json:"timezone"`
	Locale      *string `json:"locale"`
}

type ProfileResponse struct {
	UserResponse

	Timezone string `json:"timezone"`
	Locale   string `json:"locale"`
}

func (h *UserHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req LoginRequest

	if !readJSON(w, r, &req) {
		return
	}

	tokens, err := h.useCase.Login(
		r.Context(),
		user.LoginInput{
			Email:    req.Email,
			Password: req.Password,
		},
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	writeTokens(w, http.StatusOK, tokens)
}

func (h *UserHandler) GetProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, r, 401, "UNAUTHORIZED", "unauthorized")
		return
	}

	u, err := h.useCase.GetProfile(
		r.Context(),
		principal.UserID,
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, profileResponse(u))
}

func (h *UserHandler) UpdateProfile(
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

	u, err := h.useCase.UpdateProfile(
		r.Context(),
		principal.UserID,
		user.UpdateProfileInput{
			DisplayName: req.DisplayName,
			Timezone:    req.Timezone,
			Locale:      req.Locale,
		},
	)
	if err != nil {
		handleUserError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, profileResponse(u))
}

func writeTokens(
	w http.ResponseWriter,
	status int,
	tokens *user.Tokens,
) {
	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, status, TokenResponse{
		AccessToken:     tokens.AccessToken,
		AccessExpiresIn: tokens.AccessExpiresIn,
		RefreshToken:    tokens.RefreshToken,
	})
}

func profileResponse(u *user.User) ProfileResponse {
	return ProfileResponse{
		UserResponse: UserResponse{
			ID:          u.ID,
			Email:       u.Email,
			Role:        u.Role,
			Status:      u.Status,
			DisplayName: u.DisplayName,
			CreatedAt:   u.CreatedAt,
		},
		Timezone: u.Timezone,
		Locale:   u.Locale,
	}
}
