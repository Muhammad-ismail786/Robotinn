package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/domain"
)

var ErrRiderNotFound = errors.New("rider not found")

type RiderRepository interface {
	Create(ctx context.Context, rider domain.Rider) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (domain.Rider, error)
	Update(ctx context.Context, rider domain.Rider) error
}
