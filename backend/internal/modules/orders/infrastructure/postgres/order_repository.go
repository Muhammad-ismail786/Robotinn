package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/ports"
)

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Create(
	ctx context.Context,
	order domain.Order,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO orders (
			id,
			customer_id,
			pickup_address_id,
			delivery_address_id,
			rider_id,
			status,
			notes,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		`,
		order.ID,
		order.CustomerID,
		order.PickupAddressID,
		order.DeliveryAddressID,
		order.RiderID,
		order.Status,
		order.Notes,
		order.CreatedAt,
		order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}

	return nil
}

func (r *OrderRepository) GetByID(
	ctx context.Context,
	customerID, orderID uuid.UUID,
) (domain.Order, error) {
	var order domain.Order

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			customer_id,
			pickup_address_id,
			delivery_address_id,
			rider_id,
			status,
			notes,
			created_at,
			updated_at
		FROM orders
		WHERE id = $1
		  AND customer_id = $2
		`,
		orderID,
		customerID,
	).Scan(
		&order.ID,
		&order.CustomerID,
		&order.PickupAddressID,
		&order.DeliveryAddressID,
		&order.RiderID,
		&order.Status,
		&order.Notes,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, ports.ErrOrderNotFound
		}

		return domain.Order{}, fmt.Errorf("get order: %w", err)
	}

	return order, nil
}

func (r *OrderRepository) GetByRiderID(
	ctx context.Context,
	riderID uuid.UUID,
	orderID uuid.UUID,
) (domain.Order, error) {
	var order domain.Order

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			customer_id,
			pickup_address_id,
			delivery_address_id,
			rider_id,
			status,
			notes,
			created_at,
			updated_at
		FROM orders
		WHERE id = $1
		  AND rider_id = $2
		`,
		orderID,
		riderID,
	).Scan(
		&order.ID,
		&order.CustomerID,
		&order.PickupAddressID,
		&order.DeliveryAddressID,
		&order.RiderID,
		&order.Status,
		&order.Notes,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, ports.ErrOrderNotFound
		}

		return domain.Order{}, fmt.Errorf("get order by rider: %w", err)
	}

	return order, nil
}

func (r *OrderRepository) ListByCustomerID(
	ctx context.Context,
	customerID uuid.UUID,
) ([]domain.Order, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			customer_id,
			pickup_address_id,
			delivery_address_id,
			rider_id,
			status,
			notes,
			created_at,
			updated_at
		FROM orders
		WHERE customer_id = $1
		ORDER BY created_at DESC
		`,
		customerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	defer rows.Close()

	var orders []domain.Order

	for rows.Next() {
		var order domain.Order

		if err := rows.Scan(
			&order.ID,
			&order.CustomerID,
			&order.PickupAddressID,
			&order.DeliveryAddressID,
			&order.RiderID,
			&order.Status,
			&order.Notes,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list orders rows: %w", err)
	}

	return orders, nil
}

func (r *OrderRepository) ListByRiderID(
	ctx context.Context,
	riderID uuid.UUID,
) ([]domain.Order, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			customer_id,
			pickup_address_id,
			delivery_address_id,
			rider_id,
			status,
			notes,
			created_at,
			updated_at
		FROM orders
		WHERE rider_id = $1
		ORDER BY created_at DESC
		`,
		riderID,
	)
	if err != nil {
		return nil, fmt.Errorf("list rider orders: %w", err)
	}

	defer rows.Close()

	var orders []domain.Order

	for rows.Next() {
		var order domain.Order

		if err := rows.Scan(
			&order.ID,
			&order.CustomerID,
			&order.PickupAddressID,
			&order.DeliveryAddressID,
			&order.RiderID,
			&order.Status,
			&order.Notes,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan rider order: %w", err)
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list rider orders rows: %w", err)
	}

	return orders, nil
}

func (r *OrderRepository) Cancel(
	ctx context.Context,
	customerID, orderID uuid.UUID,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE orders
		SET
			status = 'cancelled',
			updated_at = NOW()
		WHERE id = $1
		  AND customer_id = $2
		`,
		orderID,
		customerID,
	)
	if err != nil {
		return fmt.Errorf("cancel order: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrOrderNotFound
	}

	return nil
}

func (r *OrderRepository) UpdateStatus(
	ctx context.Context,
	customerID, orderID uuid.UUID,
	status string,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE orders
		SET
			status = $1,
			updated_at = NOW()
		WHERE id = $2
		  AND customer_id = $3
		`,
		status,
		orderID,
		customerID,
	)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrOrderNotFound
	}

	return nil
}

var _ ports.OrderRepository = (*OrderRepository)(nil)

func (r *OrderRepository) AssignRider(
	ctx context.Context,
	orderID uuid.UUID,
	riderID uuid.UUID,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE orders
		SET
			rider_id = $1,
			status = $2,
			updated_at = NOW()
		WHERE id = $3
		`,
		riderID,
		domain.OrderStatusAssigned,
		orderID,
	)
	if err != nil {
		return fmt.Errorf("assign rider to order: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrOrderNotFound
	}

	return nil
}

func (r *OrderRepository) UpdateRiderOrderStatus(
	ctx context.Context,
	riderID uuid.UUID,
	orderID uuid.UUID,
	status string,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE orders
		SET
			status = $1,
			updated_at = NOW()
		WHERE id = $2
		  AND rider_id = $3
		`,
		status,
		orderID,
		riderID,
	)
	if err != nil {
		return fmt.Errorf("update rider order status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrOrderNotFound
	}

	return nil
}
