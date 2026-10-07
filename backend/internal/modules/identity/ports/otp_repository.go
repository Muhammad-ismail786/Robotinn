package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type OTPCode struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	CodeHash   string
	Purpose    string
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	Attempts   int
}

type OTPRepository interface {
	Create(ctx context.Context, otp OTPCode) error
	GetLatestValid(ctx context.Context, userID uuid.UUID, purpose string) (OTPCode, error)
	Consume(ctx context.Context, id uuid.UUID) error
	IncrementAttempts(ctx context.Context, id uuid.UUID) error
}
