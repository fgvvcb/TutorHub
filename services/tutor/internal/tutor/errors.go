package tutor

import "errors"

var (
	ErrProfileNotFound = errors.New("tutor profile not found")

	ErrProfileExists = errors.New("tutor profile already exists")

	ErrInvalidProfile = errors.New("invalid tutor profile")

	ErrInvalidTimezone = errors.New("invalid timezone")

	ErrInvalidFormat = errors.New("invalid lesson format")

	ErrInvalidStatus = errors.New("invalid tutor status")

	ErrEmptyUpdate = errors.New("empty profile update")

	ErrConflict = errors.New("profile was modified concurrently")
)
