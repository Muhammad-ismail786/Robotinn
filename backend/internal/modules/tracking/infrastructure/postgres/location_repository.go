package postgres

import (
	"context"
	"errors"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RiderLocationRepository struct {
	db *pgxpool.Pool
}

func NewRiderLocationRepository(db *pgxpool.Pool) *RiderLocationRepository {
	return &RiderLocationRepository{
		db: db,
	}
}

func (r *RiderLocationRepository) Create(
	ctx context.Context,
	location domain.RiderLocation,
) error {
	query := `
		INSERT INTO rider_locations (
			id,
			rider_id,
			latitude,
			longitude,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		location.ID,
		location.RiderID,
		location.Latitude,
		location.Longitude,
		location.UpdatedAt,
	)

	return err
}

func (r *RiderLocationRepository) GetByRiderID(
	ctx context.Context,
	riderID uuid.UUID,
) (domain.RiderLocation, error) {
	query := `
		SELECT
			id,
			rider_id,
			latitude,
			longitude,
			updated_at
		FROM rider_locations
		WHERE rider_id = $1
	`

	var location domain.RiderLocation

	err := r.db.QueryRow(
		ctx,
		query,
		riderID,
	).Scan(
		&location.ID,
		&location.RiderID,
		&location.Latitude,
		&location.Longitude,
		&location.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.RiderLocation{}, errors.New("rider location not found")
		}

		return domain.RiderLocation{}, err
	}

	return location, nil
}

func (r *RiderLocationRepository) Update(
	ctx context.Context,
	location domain.RiderLocation,
) error {
	query := `
		UPDATE rider_locations
		SET
			latitude = $1,
			longitude = $2,
			updated_at = $3
		WHERE rider_id = $4
	`

	result, err := r.db.Exec(
		ctx,
		query,
		location.Latitude,
		location.Longitude,
		location.UpdatedAt,
		location.RiderID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("rider location not found")
	}

	return nil
}
