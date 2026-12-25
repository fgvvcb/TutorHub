package user

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleStudent Role = "STUDENT"
	RoleTutor   Role = "TUTOR"
	RoleAdmin   Role = "ADMIN"
)

type Status string

const (
	StatusActive  Status = "ACTIVE"
	StatusBlocked Status = "BLOCKED"
)

type User struct {
	ID          uuid.UUID
	Email       string
	Role        Role
	Status      Status
	DisplayName string
	Timezone    string
	Locale      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type RegisterInput struct {
	Email       string
	Password    string
	Role        Role
	DisplayName string
}

type Credentials struct {
	User         User
	PasswordHash string
}

type LoginInput struct {
	Email    string
	Password string
}

type UpdateProfileInput struct {
	DisplayName *string
	Timezone    *string
	Locale      *string
}

type Tokens struct {
	AccessToken     string
	AccessExpiresIn int64
	RefreshToken    string
}
