package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/domain"
)

var ErrOrderNotFound = errors.New("order not found")

type OrderRepository interface {
	Create(ctx context.Context, order domain.Order) error
	GetByID(ctx context.Context, customerID, orderID uuid.UUID) (domain.Order, error)
	GetByRiderID(ctx context.Context, riderID, orderID uuid.UUID) (domain.Order, error)
	ListByCustomerID(ctx context.Context, customerID uuid.UUID) ([]domain.Order, error)
	AssignRider(ctx context.Context, orderID uuid.UUID, riderID uuid.UUID) error
	UpdateRiderOrderStatus(ctx context.Context, riderID uuid.UUID, orderID uuid.UUID, status string) error
	Cancel(ctx context.Context, customerID, orderID uuid.UUID) error
	UpdateStatus(ctx context.Context, customerID, orderID uuid.UUID, status string) error
	ListByRiderID(ctx context.Context, riderID uuid.UUID) ([]domain.Order, error)
}
