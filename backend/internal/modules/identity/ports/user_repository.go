package ports

import (
	"context"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByPhone(ctx context.Context, phone string) (domain.User, error)

	UpdatePassword(
		ctx context.Context,
		userID uuid.UUID,
		passwordHash string,
	) error
}
