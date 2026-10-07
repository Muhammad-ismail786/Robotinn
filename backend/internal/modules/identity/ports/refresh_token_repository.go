package ports

import (
	"context"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	TokenHash         string
	ExpiresAt         int64
	RevokedAt         *int64
	ReplacedByTokenID *uuid.UUID
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token RefreshToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID, replacedByTokenID *uuid.UUID) error
}
