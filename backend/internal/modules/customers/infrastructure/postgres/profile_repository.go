package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/ports"
)

var ErrProfileNotFound = errors.New("profile not found")

type ProfileRepository struct {
	db *pgxpool.Pool
}

func NewProfileRepository(db *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{
		db: db,
	}
}

func (r *ProfileRepository) Create(
	ctx context.Context,
	profile domain.Profile,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO user_profiles (
			id,
			user_id,
			first_name,
			last_name,
			phone,
			date_of_birth,
			gender,
			profile_image,
			address,
			bio,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12
		)
		`,
		profile.ID,
		profile.UserID,
		profile.FirstName,
		profile.LastName,
		profile.Phone,
		profile.DateOfBirth,
		profile.Gender,
		profile.ProfileImage,
		profile.Address,
		profile.Bio,
		profile.CreatedAt,
		profile.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create profile: %w", err)
	}

	return nil
}

func (r *ProfileRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (domain.Profile, error) {
	var profile domain.Profile

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			first_name,
			last_name,
			phone,
			date_of_birth,
			gender,
			profile_image,
			address,
			bio,
			created_at,
			updated_at
		FROM user_profiles
		WHERE user_id = $1
		`,
		userID,
	).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.FirstName,
		&profile.LastName,
		&profile.Phone,
		&profile.DateOfBirth,
		&profile.Gender,
		&profile.ProfileImage,
		&profile.Address,
		&profile.Bio,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Profile{}, ErrProfileNotFound
		}

		return domain.Profile{}, fmt.Errorf("get profile: %w", err)
	}

	return profile, nil
}

func (r *ProfileRepository) Update(
	ctx context.Context,
	profile domain.Profile,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		UPDATE user_profiles
		SET
			first_name = $2,
			last_name = $3,
			phone = $4,
			date_of_birth = $5,
			gender = $6,
			profile_image = $7,
			address = $8,
			bio = $9,
			updated_at = NOW()
		WHERE user_id = $1
		`,
		profile.UserID,
		profile.FirstName,
		profile.LastName,
		profile.Phone,
		profile.DateOfBirth,
		profile.Gender,
		profile.ProfileImage,
		profile.Address,
		profile.Bio,
	)

	if err != nil {
		return fmt.Errorf("update profile: %w", err)
	}

	return nil
}

var _ ports.ProfileRepository = (*ProfileRepository)(nil)