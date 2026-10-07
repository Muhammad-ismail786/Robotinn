package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/domain"
)

var ErrAddressNotFound = errors.New("address not found")

type AddressRepository interface {
	Create(ctx context.Context, address domain.Address) error
	GetByID(ctx context.Context, userID, addressID uuid.UUID) (domain.Address, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Address, error)
	Update(ctx context.Context, address domain.Address) error
	Delete(ctx context.Context, userID, addressID uuid.UUID) error
}
