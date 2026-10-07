package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

var ErrOTPNotFound = errors.New("otp not found")

type OTPRepository struct {
	db *pgxpool.Pool
}

func NewOTPRepository(db *pgxpool.Pool) *OTPRepository {
	return &OTPRepository{
		db: db,
	}
}

func (r *OTPRepository) Create(
	ctx context.Context,
	otp ports.OTPCode,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO otp_codes (
			id,
			user_id,
			code_hash,
			purpose,
			expires_at,
			consumed_at,
			attempts
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		`,
		otp.ID,
		otp.UserID,
		otp.CodeHash,
		otp.Purpose,
		otp.ExpiresAt,
		otp.ConsumedAt,
		otp.Attempts,
	)

	if err != nil {
		return fmt.Errorf("create otp: %w", err)
	}

	return nil
}

func (r *OTPRepository) GetLatestValid(
	ctx context.Context,
	userID uuid.UUID,
	purpose string,
) (ports.OTPCode, error) {
	var otp ports.OTPCode

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			code_hash,
			purpose,
			expires_at,
			consumed_at,
			attempts
		FROM otp_codes
		WHERE user_id = $1
		  AND purpose = $2
		  AND consumed_at IS NULL
		  AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
		`,
		userID,
		purpose,
	).Scan(
		&otp.ID,
		&otp.UserID,
		&otp.CodeHash,
		&otp.Purpose,
		&otp.ExpiresAt,
		&otp.ConsumedAt,
		&otp.Attempts,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.OTPCode{}, ErrOTPNotFound
		}

		return ports.OTPCode{}, fmt.Errorf(
			"get latest valid otp: %w",
			err,
		)
	}

	return otp, nil
}

func (r *OTPRepository) Consume(
	ctx context.Context,
	id uuid.UUID,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		UPDATE otp_codes
		SET consumed_at = NOW()
		WHERE id = $1
		`,
		id,
	)

	if err != nil {
		return fmt.Errorf("consume otp: %w", err)
	}

	return nil
}

func (r *OTPRepository) IncrementAttempts(
	ctx context.Context,
	id uuid.UUID,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		UPDATE otp_codes
		SET attempts = attempts + 1
		WHERE id = $1
		`,
		id,
	)

	if err != nil {
		return fmt.Errorf("increment otp attempts: %w", err)
	}

	return nil
}

var _ ports.OTPRepository = (*OTPRepository)(nil)

var _ = time.Time{}
