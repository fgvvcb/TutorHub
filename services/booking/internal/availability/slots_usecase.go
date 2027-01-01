package availability

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ScheduleRepository interface {
	LoadSchedule(
		ctx context.Context,
		tutorID uuid.UUID,
		from time.Time,
		to time.Time,
	) (Schedule, error)
}

type TutorReader interface {
	CheckPublished(
		ctx context.Context,
		tutorID uuid.UUID,
	) error
}

type SlotsUseCase struct {
	repo   ScheduleRepository
	tutors TutorReader
	now    func() time.Time
}

func NewSlotsUseCase(
	repo ScheduleRepository,
	tutors TutorReader,
) *SlotsUseCase {
	return &SlotsUseCase{
		repo:   repo,
		tutors: tutors,
		now:    time.Now,
	}
}

func (uc *SlotsUseCase) GetSlots(
	ctx context.Context,
	input SlotInput,
) (*SlotResult, error) {
	if err := validateSlotInput(&input); err != nil {
		return nil, err
	}

	if err := uc.tutors.CheckPublished(
		ctx,
		input.TutorID,
	); err != nil {
		return nil, err
	}

	result := &SlotResult{
		TutorID:         input.TutorID,
		DurationMinutes: input.DurationMinutes,
		Items:           make([]Slot, 0),
	}

	now := uc.now().UTC()

	if !input.To.After(now) {
		return result, nil
	}

	from := input.From.UTC()
	to := input.To.UTC()

	if from.Before(now) {
		from = now
	}

	schedule, err := uc.repo.LoadSchedule(
		ctx,
		input.TutorID,
		from,
		to,
	)
	if err != nil {
		return nil, err
	}

	intervals, err := buildAvailableIntervals(
		schedule,
		from,
		to,
	)
	if err != nil {
		return nil, err
	}

	duration := time.Duration(input.DurationMinutes) * time.Minute

	result.Items = generateSlots(
		intervals,
		duration,
		uc.now().UTC(),
	)

	return result, nil
}

func validateSlotInput(input *SlotInput) error {
	if input.TutorID == uuid.Nil {
		return ErrTutorNotFound
	}

	if input.From.IsZero() || input.To.IsZero() {
		return ErrInvalidSearchRange
	}

	if !input.From.Before(input.To) {
		return ErrInvalidSearchRange
	}

	if input.To.Sub(input.From) > MaxSearchRange {
		return ErrSearchRangeTooLarge
	}

	if input.DurationMinutes == 0 {
		input.DurationMinutes = DefaultDurationMinutes
	}

	if input.DurationMinutes < MinDurationMinutes ||
		input.DurationMinutes > MaxDurationMinutes {
		return ErrInvalidDuration
	}

	return nil
}
