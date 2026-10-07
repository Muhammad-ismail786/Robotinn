package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/ports"
)

type RiderRepository struct {
	db *pgxpool.Pool
}

func NewRiderRepository(db *pgxpool.Pool) *RiderRepository {
	return &RiderRepository{
		db: db,
	}
}

func (r *RiderRepository) Create(
	ctx context.Context,
	rider domain.Rider,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO riders (
			id,
			user_id,
			vehicle_type,
			vehicle_number,
			status,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
		`,
		rider.ID,
		rider.UserID,
		rider.VehicleType,
		rider.VehicleNumber,
		rider.Status,
		rider.CreatedAt,
		rider.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create rider: %w", err)
	}

	return nil
}

func (r *RiderRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (domain.Rider, error) {
	var rider domain.Rider

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			vehicle_type,
			vehicle_number,
			status,
			created_at,
			updated_at
		FROM riders
		WHERE user_id = $1
		`,
		userID,
	).Scan(
		&rider.ID,
		&rider.UserID,
		&rider.VehicleType,
		&rider.VehicleNumber,
		&rider.Status,
		&rider.CreatedAt,
		&rider.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Rider{}, ports.ErrRiderNotFound
		}

		return domain.Rider{}, fmt.Errorf("get rider: %w", err)
	}

	return rider, nil
}

func (r *RiderRepository) Update(
	ctx context.Context,
	rider domain.Rider,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE riders
		SET
			vehicle_type = $1,
			vehicle_number = $2,
			status = $3,
			updated_at = NOW()
		WHERE id = $4
		  AND user_id = $5
		`,
		rider.VehicleType,
		rider.VehicleNumber,
		rider.Status,
		rider.ID,
		rider.UserID,
	)
	if err != nil {
		return fmt.Errorf("update rider: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrRiderNotFound
	}

	return nil
}

var _ ports.RiderRepository = (*RiderRepository)(nil)
