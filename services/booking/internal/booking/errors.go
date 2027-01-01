package booking

import "errors"

var (
	ErrInvalidBooking = errors.New("invalid booking")

	ErrInvalidDuration = errors.New("invalid lesson duration")

	ErrInvalidStartTime = errors.New("invalid booking start time")

	ErrStartTooSoon = errors.New("booking starts too soon")

	ErrTutorNotFound = errors.New("tutor not found")

	ErrSubjectNotFound = errors.New("subject not offered by tutor")

	ErrTimeConflict = errors.New("booking time conflict")

	ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")

	ErrIdempotencyKeyReused = errors.New("idempotency key reused")

	ErrRateLimit = errors.New("booking rate limit exceeded")

	ErrUnavailable = errors.New("service temporarily unavailable")
)
