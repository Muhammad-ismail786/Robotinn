package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type RefreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(
	ctx context.Context,
	token ports.RefreshToken,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		INSERT INTO refresh_tokens (
			id,
			user_id,
			token_hash,
			expires_at,
			revoked_at,
			replaced_by_token_id
		)
		VALUES ($1, $2, $3, to_timestamp($4), $5, $6)
		`,
		token.ID,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
		nil,
		token.ReplacedByTokenID,
	)

	if err != nil {
		return fmt.Errorf("create refresh token: %w", err)
	}

	return nil
}

func (r *RefreshTokenRepository) GetByTokenHash(
	ctx context.Context,
	tokenHash string,
) (ports.RefreshToken, error) {
	var token ports.RefreshToken

	var expiresAt int64
	var revokedAt *int64

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			user_id,
			token_hash,
			EXTRACT(EPOCH FROM expires_at)::BIGINT,
			EXTRACT(EPOCH FROM revoked_at)::BIGINT,
			replaced_by_token_id
		FROM refresh_tokens
		WHERE token_hash = $1
		`,
		tokenHash,
	).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&expiresAt,
		&revokedAt,
		&token.ReplacedByTokenID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.RefreshToken{}, ErrRefreshTokenNotFound
		}

		return ports.RefreshToken{}, fmt.Errorf(
			"get refresh token: %w",
			err,
		)
	}

	token.ExpiresAt = expiresAt
	token.RevokedAt = revokedAt

	return token, nil
}

func (r *RefreshTokenRepository) Revoke(
	ctx context.Context,
	id uuid.UUID,
	replacedByTokenID *uuid.UUID,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		UPDATE refresh_tokens
		SET
			revoked_at = NOW(),
			replaced_by_token_id = $2
		WHERE id = $1
		`,
		id,
		replacedByTokenID,
	)

	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}
