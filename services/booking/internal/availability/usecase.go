package availability

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	ReplaceRules(
		ctx context.Context,
		tutorID uuid.UUID,
		rules []Rule,
	) error

	CreateException(
		ctx context.Context,
		exception Exception,
	) (*Exception, error)

	DeleteException(
		ctx context.Context,
		tutorID uuid.UUID,
		exceptionID uuid.UUID,
	) error
}

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) *UseCase {
	return &UseCase{
		repo: repo,
	}
}

func (uc *UseCase) ReplaceRules(
	ctx context.Context,
	profile TutorProfile,
	inputs []RuleInput,
) error {
	if profile.ID == uuid.Nil {
		return ErrTutorNotFound
	}

	if profile.Timezone == "" || profile.Timezone == "Local" {
		return ErrInvalidTimezone
	}

	if _, err := time.LoadLocation(profile.Timezone); err != nil {
		return ErrInvalidTimezone
	}

	rules := make([]Rule, 0, len(inputs))

	for _, input := range inputs {
		rule, err := buildRule(profile, input)
		if err != nil {
			return err
		}

		rules = append(rules, rule)
	}

	if err := validateOverlaps(rules); err != nil {
		return err
	}

	return uc.repo.ReplaceRules(ctx, profile.ID, rules)
}

func (uc *UseCase) CreateException(
	ctx context.Context,
	tutorID uuid.UUID,
	input CreateExceptionInput,
) (*Exception, error) {
	if tutorID == uuid.Nil {
		return nil, ErrTutorNotFound
	}

	if input.StartsAt.IsZero() || input.EndsAt.IsZero() {
		return nil, ErrInvalidInterval
	}

	start := input.StartsAt.UTC().Truncate(time.Microsecond)
	end := input.EndsAt.UTC().Truncate(time.Microsecond)

	if !start.Before(end) {
		return nil, ErrInvalidInterval
	}

	switch input.Kind {
	case KindAvailable, KindUnavailable:
	default:
		return nil, ErrInvalidExceptionKind
	}

	exception := Exception{
		TutorID:  tutorID,
		StartsAt: start,
		EndsAt:   end,
		Kind:     input.Kind,
	}

	return uc.repo.CreateException(ctx, exception)
}

func (uc *UseCase) DeleteException(
	ctx context.Context,
	tutorID uuid.UUID,
	exceptionID uuid.UUID,
) error {
	if tutorID == uuid.Nil {
		return ErrTutorNotFound
	}

	if exceptionID == uuid.Nil {
		return ErrExceptionNotFound
	}

	return uc.repo.DeleteException(ctx, tutorID, exceptionID)
}

func buildRule(
	profile TutorProfile,
	input RuleInput,
) (Rule, error) {
	if input.Weekday < 1 || input.Weekday > 7 {
		return Rule{}, ErrInvalidWeekday
	}

	start, err := time.Parse("15:04", input.LocalStart)
	if err != nil || start.Format("15:04") != input.LocalStart {
		return Rule{}, ErrInvalidTime
	}

	end, err := time.Parse("15:04", input.LocalEnd)
	if err != nil || end.Format("15:04") != input.LocalEnd {
		return Rule{}, ErrInvalidTime
	}

	if !start.Before(end) {
		return Rule{}, ErrInvalidInterval
	}

	validFrom, err := time.Parse(time.DateOnly, input.ValidFrom)
	if err != nil || validFrom.Year() < 1 {
		return Rule{}, ErrInvalidDate
	}

	var validUntil *time.Time

	if input.ValidUntil != nil {
		date, err := time.Parse(time.DateOnly, *input.ValidUntil)
		if err != nil || date.Year() < 1 {
			return Rule{}, ErrInvalidDate
		}

		if date.Before(validFrom) {
			return Rule{}, ErrInvalidDate
		}

		validUntil = &date
	}

	return Rule{
		TutorID:    profile.ID,
		Weekday:    input.Weekday,
		LocalStart: input.LocalStart,
		LocalEnd:   input.LocalEnd,
		Timezone:   profile.Timezone,
		ValidFrom:  validFrom,
		ValidUntil: validUntil,
	}, nil
}

func validateOverlaps(rules []Rule) error {
	for i := 0; i < len(rules); i++ {
		for j := i + 1; j < len(rules); j++ {
			first := rules[i]
			second := rules[j]

			if first.Weekday != second.Weekday {
				continue
			}

			if !haveCommonWeekday(first, second) {
				continue
			}

			if first.LocalStart < second.LocalEnd &&
				second.LocalStart < first.LocalEnd {
				return ErrOverlappingRules
			}
		}
	}

	return nil
}

func haveCommonWeekday(first, second Rule) bool {
	start := first.ValidFrom

	if second.ValidFrom.After(start) {
		start = second.ValidFrom
	}

	weekday := int(start.Weekday())

	if weekday == 0 {
		weekday = 7
	}

	offset := (first.Weekday - weekday + 7) % 7

	next := start.AddDate(0, 0, offset)

	if first.ValidUntil != nil && next.After(*first.ValidUntil) {
		return false
	}

	if second.ValidUntil != nil && next.After(*second.ValidUntil) {
		return false
	}

	return true
}
