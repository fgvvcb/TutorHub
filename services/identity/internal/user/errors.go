package user

import "errors"

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidRole        = errors.New("invalid role")
	ErrInvalidDisplayName = errors.New("invalid display name")
	ErrUnavailable        = errors.New("service unavailable")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrAccountBlocked     = errors.New("account blocked")
	ErrInvalidTimezone    = errors.New("invalid timezone")
	ErrInvalidLocale      = errors.New("invalid locale")
	ErrEmptyUpdate        = errors.New("empty update")
)
