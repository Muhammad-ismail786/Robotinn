package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/ports"
)

type AddressRepository struct {
	db *pgxpool.Pool
}

func NewAddressRepository(db *pgxpool.Pool) *AddressRepository {
	return &AddressRepository{
		db: db,
	}
}

func (r *AddressRepository) Create(
	ctx context.Context,
	address domain.Address,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO addresses (
			id,
			user_id,
			label,
			address_line,
			city,
			area,
			latitude,
			longitude,
			is_default,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11
		)
		`,
		address.ID,
		address.UserID,
		address.Label,
		address.AddressLine,
		address.City,
		address.Area,
		address.Latitude,
		address.Longitude,
		address.IsDefault,
		address.CreatedAt,
		address.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create address: %w", err)
	}

	return nil
}

func (r *AddressRepository) GetByID(
	ctx context.Context,
	userID, addressID uuid.UUID,
) (domain.Address, error) {
	var address domain.Address

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			label,
			address_line,
			city,
			area,
			latitude,
			longitude,
			is_default,
			created_at,
			updated_at
		FROM addresses
		WHERE id = $1
		  AND user_id = $2
		`,
		addressID,
		userID,
	).Scan(
		&address.ID,
		&address.UserID,
		&address.Label,
		&address.AddressLine,
		&address.City,
		&address.Area,
		&address.Latitude,
		&address.Longitude,
		&address.IsDefault,
		&address.CreatedAt,
		&address.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Address{}, ports.ErrAddressNotFound
		}

		return domain.Address{}, fmt.Errorf("get address: %w", err)
	}

	return address, nil
}

func (r *AddressRepository) ListByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.Address, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			user_id,
			label,
			address_line,
			city,
			area,
			latitude,
			longitude,
			is_default,
			created_at,
			updated_at
		FROM addresses
		WHERE user_id = $1
		ORDER BY is_default DESC, created_at DESC
		`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list addresses: %w", err)
	}
	defer rows.Close()

	var addresses []domain.Address

	for rows.Next() {
		var address domain.Address

		if err := rows.Scan(
			&address.ID,
			&address.UserID,
			&address.Label,
			&address.AddressLine,
			&address.City,
			&address.Area,
			&address.Latitude,
			&address.Longitude,
			&address.IsDefault,
			&address.CreatedAt,
			&address.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan address: %w", err)
		}

		addresses = append(addresses, address)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list addresses rows: %w", err)
	}

	return addresses, nil
}

func (r *AddressRepository) Update(
	ctx context.Context,
	address domain.Address,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		UPDATE addresses
		SET
			label = $3,
			address_line = $4,
			city = $5,
			area = $6,
			latitude = $7,
			longitude = $8,
			is_default = $9,
			updated_at = NOW()
		WHERE id = $1
		  AND user_id = $2
		`,
		address.ID,
		address.UserID,
		address.Label,
		address.AddressLine,
		address.City,
		address.Area,
		address.Latitude,
		address.Longitude,
		address.IsDefault,
	)
	if err != nil {
		return fmt.Errorf("update address: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrAddressNotFound
	}

	return nil
}

func (r *AddressRepository) Delete(
	ctx context.Context,
	userID, addressID uuid.UUID,
) error {
	result, err := r.db.Exec(
		ctx,
		`
		DELETE FROM addresses
		WHERE id = $1
		  AND user_id = $2
		`,
		addressID,
		userID,
	)
	if err != nil {
		return fmt.Errorf("delete address: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ports.ErrAddressNotFound
	}

	return nil
}

var _ ports.AddressRepository = (*AddressRepository)(nil)
