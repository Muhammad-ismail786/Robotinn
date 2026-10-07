package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/ports"
)

type OrderService struct {
	orderRepo ports.OrderRepository
}

func NewOrderService(orderRepo ports.OrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	customerID uuid.UUID,
	pickupAddressID *uuid.UUID,
	deliveryAddressID *uuid.UUID,
	notes *string,
) (domain.Order, error) {
	order := domain.Order{
		ID:                uuid.New(),
		CustomerID:        customerID,
		PickupAddressID:   pickupAddressID,
		DeliveryAddressID: deliveryAddressID,
		Status:            domain.OrderStatusPending,
		Notes:             notes,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return domain.Order{}, fmt.Errorf("create order: %w", err)
	}

	return order, nil
}

func (s *OrderService) GetOrder(
	ctx context.Context,
	customerID, orderID uuid.UUID,
) (domain.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, customerID, orderID)
	if err != nil {
		return domain.Order{}, fmt.Errorf("get order: %w", err)
	}

	return order, nil
}

func (s *OrderService) ListOrders(
	ctx context.Context,
	customerID uuid.UUID,
) ([]domain.Order, error) {
	orders, err := s.orderRepo.ListByCustomerID(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	return orders, nil
}

func (s *OrderService) CancelOrder(
	ctx context.Context,
	customerID, orderID uuid.UUID,
) error {
	if err := s.orderRepo.Cancel(ctx, customerID, orderID); err != nil {
		return fmt.Errorf("cancel order: %w", err)
	}

	return nil
}

func (s *OrderService) UpdateOrderStatus(
	ctx context.Context,
	customerID, orderID uuid.UUID,
	newStatus string,
) error {
	order, err := s.orderRepo.GetByID(ctx, customerID, orderID)
	if err != nil {
		return fmt.Errorf("get order: %w", err)
	}

	if !isValidStatusTransition(order.Status, newStatus) {
		return fmt.Errorf(
			"invalid status transition: %s -> %s",
			order.Status,
			newStatus,
		)
	}

	if err := s.orderRepo.UpdateStatus(
		ctx,
		customerID,
		orderID,
		newStatus,
	); err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	return nil
}

func isValidStatusTransition(currentStatus, newStatus string) bool {
	switch currentStatus {
	case domain.OrderStatusPending:
		return newStatus == domain.OrderStatusAssigned ||
			newStatus == domain.OrderStatusCancelled

	case domain.OrderStatusAssigned:
		return newStatus == domain.OrderStatusPickedUp

	case domain.OrderStatusPickedUp:
		return newStatus == domain.OrderStatusOnTheWay

	case domain.OrderStatusOnTheWay:
		return newStatus == domain.OrderStatusDelivered

	case domain.OrderStatusDelivered, domain.OrderStatusCancelled:
		return false

	default:
		return false
	}
}

func (s *OrderService) AssignOrderToRider(
	ctx context.Context,
	orderID uuid.UUID,
	riderID uuid.UUID,
) error {
	if err := s.orderRepo.AssignRider(
		ctx,
		orderID,
		riderID,
	); err != nil {
		return fmt.Errorf("assign rider: %w", err)
	}

	return nil
}

func (s *OrderService) ListOrdersByRider(
	ctx context.Context,
	riderID uuid.UUID,
) ([]domain.Order, error) {
	orders, err := s.orderRepo.ListByRiderID(ctx, riderID)
	if err != nil {
		return nil, fmt.Errorf("list rider orders: %w", err)
	}

	return orders, nil
}

func (s *OrderService) UpdateRiderOrderStatus(
	ctx context.Context,
	riderID uuid.UUID,
	orderID uuid.UUID,
	status string,
) error {
	if status != domain.OrderStatusPickedUp &&
		status != domain.OrderStatusOnTheWay &&
		status != domain.OrderStatusDelivered {
		return fmt.Errorf("invalid rider order status")
	}

	order, err := s.orderRepo.GetByRiderID(
		ctx,
		riderID,
		orderID,
	)
	if err != nil {
		return fmt.Errorf("get rider order: %w", err)
	}

	if !isValidStatusTransition(order.Status, status) {
		return fmt.Errorf(
			"invalid order status transition: %s -> %s",
			order.Status,
			status,
		)
	}

	if err := s.orderRepo.UpdateRiderOrderStatus(
		ctx,
		riderID,
		orderID,
		status,
	); err != nil {
		return fmt.Errorf("update rider order status: %w", err)
	}

	return nil
}
