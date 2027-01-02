package tutor

import (
	"context"

	"github.com/google/uuid"
)

type Subject struct {
	ID   uuid.UUID
	Slug string
	Name string
}

type TutorSubject struct {
	SubjectID              uuid.UUID
	Slug                   string
	Name                   string
	PriceMinor             int64
	Currency               string
	DefaultDurationMinutes int
}

type SubjectInput struct {
	SubjectID              uuid.UUID
	PriceMinor             int64
	Currency               string
	DefaultDurationMinutes int
}

const (
	CurrencyRUB = "RUB"

	MinLessonDuration = 15
	MaxLessonDuration = 240
)

type SubjectRepository interface {
	ListActive(
		ctx context.Context,
	) ([]Subject, error)

	ListByTutorID(
		ctx context.Context,
		tutorID uuid.UUID,
	) ([]TutorSubject, error)

	Replace(
		ctx context.Context,
		userID uuid.UUID,
		subjects []SubjectInput,
	) error
}

func (uc *UseCase) ListSubjects(
	ctx context.Context,
) ([]Subject, error) {
	return uc.subjectRepo.ListActive(ctx)
}

func (uc *UseCase) ReplaceSubjects(
	ctx context.Context,
	userID uuid.UUID,
	subjects []SubjectInput,
) error {
	if userID == uuid.Nil {
		return ErrInvalidProfile
	}

	if subjects == nil {
		return ErrInvalidSubject
	}

	if err := validateSubjects(subjects); err != nil {
		return err
	}

	return uc.subjectRepo.Replace(ctx, userID, subjects)
}

func validateSubjects(subjects []SubjectInput) error {
	seen := make(map[uuid.UUID]struct{}, len(subjects))

	for _, subject := range subjects {
		if subject.SubjectID == uuid.Nil {
			return ErrInvalidSubject
		}

		if _, exists := seen[subject.SubjectID]; exists {
			return ErrDuplicateSubject
		}

		seen[subject.SubjectID] = struct{}{}

		if subject.PriceMinor < 0 {
			return ErrInvalidPrice
		}

		if subject.Currency != CurrencyRUB {
			return ErrInvalidCurrency
		}

		if subject.DefaultDurationMinutes < MinLessonDuration ||
			subject.DefaultDurationMinutes > MaxLessonDuration {
			return ErrInvalidDuration
		}
	}

	return nil
}
