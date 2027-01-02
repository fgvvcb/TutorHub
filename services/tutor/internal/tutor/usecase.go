package tutor

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Repository interface {
	Create(
		ctx context.Context,
		profile Profile,
	) (*Profile, error)

	FindByID(
		ctx context.Context,
		id uuid.UUID,
	) (*Profile, error)

	FindByUserID(
		ctx context.Context,
		userID uuid.UUID,
	) (*Profile, error)

	Update(
		ctx context.Context,
		profile Profile,
	) (*Profile, error)

	UpdateStatus(
		ctx context.Context,
		id uuid.UUID,
		status Status,
	) error
}

type UseCase struct {
	repo        Repository
	subjectRepo SubjectRepository
}

func NewUseCase(
	repo Repository,
	subjectRepo SubjectRepository,
) *UseCase {
	return &UseCase{
		repo:        repo,
		subjectRepo: subjectRepo,
	}
}

func (uc *UseCase) CreateProfile(
	ctx context.Context,
	userID uuid.UUID,
	input CreateProfileInput,
) (*Profile, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalidProfile
	}

	profile := Profile{
		UserID:          userID,
		DisplayName:     input.DisplayName,
		Headline:        input.Headline,
		Bio:             input.Bio,
		ExperienceYears: input.ExperienceYears,
		Timezone:        input.Timezone,
		City:            input.City,
		OnlineEnabled:   input.OnlineEnabled,
		OfflineEnabled:  input.OfflineEnabled,
		Status:          StatusPublished,
	}

	if err := validateProfile(&profile); err != nil {
		return nil, err
	}

	return uc.repo.Create(ctx, profile)
}

func (uc *UseCase) GetProfile(
	ctx context.Context,
	id uuid.UUID,
) (*Profile, error) {
	profile, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if profile.Status != StatusPublished {
		return nil, ErrProfileNotFound
	}

	subjects, err := uc.subjectRepo.ListByTutorID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}

	profile.Subjects = subjects

	return profile, nil
}

func (uc *UseCase) UpdateProfile(
	ctx context.Context,
	userID uuid.UUID,
	input UpdateProfileInput,
) (*Profile, error) {
	if input == (UpdateProfileInput{}) {
		return nil, ErrEmptyUpdate
	}

	profile, err := uc.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if input.DisplayName != nil {
		profile.DisplayName = *input.DisplayName
	}

	if input.Headline != nil {
		profile.Headline = *input.Headline
	}

	if input.Bio != nil {
		profile.Bio = *input.Bio
	}

	if input.ExperienceYears != nil {
		profile.ExperienceYears = *input.ExperienceYears
	}

	if input.Timezone != nil {
		profile.Timezone = *input.Timezone
	}

	if input.City != nil {
		profile.City = input.City
	}

	if input.OnlineEnabled != nil {
		profile.OnlineEnabled = *input.OnlineEnabled
	}

	if input.OfflineEnabled != nil {
		profile.OfflineEnabled = *input.OfflineEnabled
	}

	if err := validateProfile(profile); err != nil {
		return nil, err
	}

	return uc.repo.Update(ctx, *profile)
}

func (uc *UseCase) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status Status,
) error {
	switch status {
	case StatusPublished, StatusHidden:
		return uc.repo.UpdateStatus(ctx, id, status)

	default:
		return ErrInvalidStatus
	}
}

func validateProfile(profile *Profile) error {
	profile.DisplayName = strings.TrimSpace(profile.DisplayName)
	profile.Headline = strings.TrimSpace(profile.Headline)
	profile.Bio = strings.TrimSpace(profile.Bio)
	profile.Timezone = strings.TrimSpace(profile.Timezone)

	if !validText(profile.DisplayName, 120) {
		return ErrInvalidProfile
	}

	if !validText(profile.Headline, 200) {
		return ErrInvalidProfile
	}

	if !validText(profile.Bio, 5000) {
		return ErrInvalidProfile
	}

	if profile.ExperienceYears < 0 ||
		profile.ExperienceYears > 80 {
		return ErrInvalidProfile
	}

	if !validText(profile.Timezone, 64) ||
		profile.Timezone == "Local" {
		return ErrInvalidTimezone
	}

	if _, err := time.LoadLocation(profile.Timezone); err != nil {
		return ErrInvalidTimezone
	}

	if !profile.OnlineEnabled && !profile.OfflineEnabled {
		return ErrInvalidFormat
	}

	if profile.City != nil {
		city := strings.TrimSpace(*profile.City)

		if city == "" {
			profile.City = nil
		} else {
			if !validText(city, 120) {
				return ErrInvalidProfile
			}

			profile.City = &city
		}
	}

	if profile.OfflineEnabled && profile.City == nil {
		return ErrInvalidFormat
	}

	return nil
}

func validText(value string, maxLength int) bool {
	return value != "" &&
		utf8.ValidString(value) &&
		!strings.ContainsRune(value, 0) &&
		utf8.RuneCountInString(value) <= maxLength
}

func (uc *UseCase) GetOwnProfile(
	ctx context.Context,
	userID uuid.UUID,
) (*Profile, error) {
	return uc.repo.FindByUserID(ctx, userID)
}
