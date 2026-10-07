package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	user domain.User,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO users (
			id,
			email,
			phone,
			password_hash,
			first_name,
			last_name,
			is_active,
			email_verified_at,
			phone_verified_at,
			last_login_at,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12
		)
		`,
		user.ID,
		user.Email,
		user.Phone,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		user.IsActive,
		user.EmailVerifiedAt,
		user.PhoneVerifiedAt,
		user.LastLoginAt,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.User, error) {
	var user domain.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			email,
			phone,
			password_hash,
			first_name,
			last_name,
			is_active,
			email_verified_at,
			phone_verified_at,
			last_login_at,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
		`,
		id,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.PhoneVerifiedAt,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	var user domain.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			email,
			phone,
			password_hash,
			first_name,
			last_name,
			is_active,
			email_verified_at,
			phone_verified_at,
			last_login_at,
			created_at,
			updated_at
		FROM users
		WHERE email = $1
		`,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.PhoneVerifiedAt,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetByPhone(
	ctx context.Context,
	phone string,
) (domain.User, error) {
	var user domain.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			email,
			phone,
			password_hash,
			first_name,
			last_name,
			is_active,
			email_verified_at,
			phone_verified_at,
			last_login_at,
			created_at,
			updated_at
		FROM users
		WHERE phone = $1
		`,
		phone,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.PhoneVerifiedAt,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user by phone: %w", err)
	}

	return user, nil
}
func (r *UserRepository) UpdatePassword(
	ctx context.Context,
	userID uuid.UUID,
	passwordHash string,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		UPDATE users
		SET
			password_hash = $2,
			updated_at = NOW()
		WHERE id = $1
		`,
		userID,
		passwordHash,
	)

	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}

	return nil
}
