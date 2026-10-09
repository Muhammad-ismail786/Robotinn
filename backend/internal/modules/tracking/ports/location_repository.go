package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/domain"
)

type RiderLocationRepository interface {
	Create(ctx context.Context, location domain.RiderLocation) error
	GetByRiderID(ctx context.Context, riderID uuid.UUID) (domain.RiderLocation, error)
	Update(ctx context.Context, location domain.RiderLocation) error
}
