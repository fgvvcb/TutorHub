package availability

import "errors"

var (
	ErrTutorNotFound = errors.New("tutor profile not found")

	ErrInvalidWeekday = errors.New("invalid weekday")

	ErrInvalidTime = errors.New("invalid local time")

	ErrInvalidDate = errors.New("invalid date")

	ErrInvalidTimezone = errors.New("invalid timezone")

	ErrInvalidInterval = errors.New("invalid time interval")

	ErrOverlappingRules = errors.New("overlapping availability rules")

	ErrInvalidExceptionKind = errors.New("invalid exception kind")

	ErrExceptionNotFound = errors.New("availability exception not found")

	ErrExceptionExists = errors.New("availability exception already exists")

	ErrUnauthorized = errors.New("unauthorized")

	ErrForbidden = errors.New("forbidden")

	ErrUnavailable = errors.New("service temporarily unavailable")
)
