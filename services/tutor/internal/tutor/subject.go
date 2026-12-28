package tutor

import "github.com/google/uuid"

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
