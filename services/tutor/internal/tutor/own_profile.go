package tutor

import (
	"context"

	"github.com/google/uuid"
)

func (uc *UseCase) GetOwnProfile(
	ctx context.Context,
	userID uuid.UUID,
) (*Profile, error) {
	return uc.repo.FindByUserID(ctx, userID)
}
