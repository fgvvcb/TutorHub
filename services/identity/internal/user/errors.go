package user

import "errors"

var (
	ErrEmailAlreadyExists  = errors.New("email already exists")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidPassword     = errors.New("invalid password")
	ErrInvalidRole         = errors.New("invalid role")
	ErrInvalidDisplayName  = errors.New("invalid display name")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUserNotFound        = errors.New("user not found")
	ErrAccountBlocked      = errors.New("account blocked")
	ErrInvalidTimezone     = errors.New("invalid timezone")
	ErrInvalidLocale       = errors.New("invalid locale")
	ErrEmptyUpdate         = errors.New("empty update")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrRefreshTokenReused  = errors.New("refresh token reused")
	ErrPasswordUnchanged   = errors.New("password unchanged")
	ErrUnavailable         = errors.New("service unavailable")
)
