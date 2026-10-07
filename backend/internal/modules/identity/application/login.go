package application

import (
	"context"
	"fmt"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type LoginUseCase struct {
	users ports.UserRepository
}

func NewLoginUseCase(
	users ports.UserRepository,
) *LoginUseCase {
	return &LoginUseCase{
		users: users,
	}
}

func (u *LoginUseCase) Execute(
	ctx context.Context,
	email string,
	password string,
) (domain.User, error) {

	user, err := u.users.GetByEmail(ctx, email)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	if !user.IsActive {
		return domain.User{}, fmt.Errorf("user is inactive")
	}

	if user.PasswordHash == nil {
		return domain.User{}, fmt.Errorf("user has no password")
	}

	if !domain.VerifyPassword(password, *user.PasswordHash) {
		return domain.User{}, fmt.Errorf("invalid email or password")
	}

	return user, nil
}
