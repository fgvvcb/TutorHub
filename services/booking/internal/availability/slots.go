package availability

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultDurationMinutes = 60

	MinDurationMinutes = 15
	MaxDurationMinutes = 240

	SlotStep = 15 * time.Minute

	MaxSearchRange = 31 * 24 * time.Hour
)

var (
	ErrInvalidSearchRange = errors.New("invalid slot search range")

	ErrSearchRangeTooLarge = errors.New("slot search range is too large")

	ErrInvalidDuration = errors.New("invalid lesson duration")
)

type SlotInput struct {
	TutorID         uuid.UUID
	From            time.Time
	To              time.Time
	DurationMinutes int
}

type Slot struct {
	StartsAt time.Time
	EndsAt   time.Time
}

type SlotResult struct {
	TutorID         uuid.UUID
	DurationMinutes int
	Items           []Slot
}

type Interval struct {
	Start time.Time
	End   time.Time
}

type Schedule struct {
	Rules      []Rule
	Exceptions []Exception
}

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
	repo    ScheduleRepository
	tutors  TutorReader
	minLead time.Duration
	now     func() time.Time
}

func NewSlotsUseCase(
	repo ScheduleRepository,
	tutors TutorReader,
	minLead time.Duration,
) *SlotsUseCase {
	return &SlotsUseCase{
		repo:    repo,
		tutors:  tutors,
		minLead: minLead,
		now:     time.Now,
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

	earliest := uc.now().UTC().Add(uc.minLead)

	if !input.To.After(earliest) {
		return result, nil
	}

	from := input.From.UTC()
	to := input.To.UTC()

	if from.Before(earliest) {
		from = earliest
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
		uc.now().UTC().Add(uc.minLead),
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
