package tutor

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPublished Status = "PUBLISHED"
	StatusHidden    Status = "HIDDEN"
)

type Profile struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	DisplayName     string
	Headline        string
	Bio             string
	ExperienceYears int
	Timezone        string
	City            *string
	OnlineEnabled   bool
	OfflineEnabled  bool
	Status          Status
	Rating          float64
	ReviewsCount    int
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Subjects        []TutorSubject
}

type CreateProfileInput struct {
	DisplayName     string
	Headline        string
	Bio             string
	ExperienceYears int
	Timezone        string
	City            *string
	OnlineEnabled   bool
	OfflineEnabled  bool
}

type UpdateProfileInput struct {
	DisplayName     *string
	Headline        *string
	Bio             *string
	ExperienceYears *int
	Timezone        *string
	City            *string
	OnlineEnabled   *bool
	OfflineEnabled  *bool
}
