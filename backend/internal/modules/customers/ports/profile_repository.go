package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/domain"
)

var ErrProfileNotFound = errors.New("profile not found")

type ProfileRepository interface {
	Create(ctx context.Context, profile domain.Profile) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (domain.Profile, error)
	Update(ctx context.Context, profile domain.Profile) error
}
