package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrInvalidStatus = errors.New("invalid account status")
	ErrSelfBlock     = errors.New("cannot change own account status")
	ErrForbidden     = errors.New("operation forbidden")
)

type AdminRepository interface {
	UpdateStatus(
		ctx context.Context,
		id uuid.UUID,
		status Status,
	) error
}

type AdminUseCase struct {
	repo AdminRepository
}

func NewAdminUseCase(repo AdminRepository) *AdminUseCase {
	return &AdminUseCase{
		repo: repo,
	}
}

func (uc *AdminUseCase) UpdateStatus(
	ctx context.Context,
	adminID uuid.UUID,
	targetID uuid.UUID,
	status Status,
) error {
	if adminID == targetID {
		return ErrSelfBlock
	}

	if status != StatusActive && status != StatusBlocked {
		return ErrInvalidStatus
	}

	if err := uc.repo.UpdateStatus(ctx, targetID, status); err != nil {
		return fmt.Errorf("update account status: %w", err)
	}

	return nil
}
