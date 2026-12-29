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

	ErrInvalidSubject = errors.New("invalid subject")

	ErrSubjectUnavailable = errors.New("subject does not exist or is inactive")

	ErrDuplicateSubject = errors.New("duplicate subject")

	ErrInvalidPrice = errors.New("invalid subject price")

	ErrInvalidCurrency = errors.New("invalid currency")

	ErrInvalidDuration = errors.New("invalid lesson duration")

	ErrInvalidSearchPrice = errors.New("invalid search price range")

	ErrInvalidSearchFormat = errors.New("invalid search format")

	ErrInvalidSearchRating = errors.New("invalid search rating")

	ErrInvalidSearchSort = errors.New("invalid search sort")

	ErrInvalidPageSize = errors.New("invalid page size")

	ErrInvalidCursor = errors.New("invalid search cursor")
)
