package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type RegisterUseCase struct {
	users ports.UserRepository
}

func NewRegisterUseCase(
	users ports.UserRepository,
) *RegisterUseCase {
	return &RegisterUseCase{
		users: users,
	}
}

func (u *RegisterUseCase) Execute(
	ctx context.Context,
	email string,
	phone string,
	password string,
	firstName string,
	lastName string,
) (domain.User, error) {

	passwordHash, err := domain.HashPassword(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()

	user := domain.User{
		ID:           uuid.New(),
		Email:        &email,
		Phone:        &phone,
		PasswordHash: &passwordHash,
		FirstName:    firstName,
		LastName:     &lastName,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := u.users.Create(ctx, user); err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
