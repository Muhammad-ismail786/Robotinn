package application

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
)

func TestLoginUseCase(t *testing.T) {
	passwordHash, err := domain.HashPassword("Password123!")
	if err != nil {
		t.Fatal(err)
	}

	email := "test@robotinn.com"

	repo := &fakeUserRepository{
		user: domain.User{
			ID:           uuid.New(),
			Email:        &email,
			PasswordHash: &passwordHash,
			FirstName:    "Muhammad",
			IsActive:     true,
		},
	}

	useCase := NewLoginUseCase(repo)

	user, err := useCase.Execute(
		context.Background(),
		"test@robotinn.com",
		"Password123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	if user.Email == nil || *user.Email != "test@robotinn.com" {
		t.Fatal("user email is incorrect")
	}

	if !user.IsActive {
		t.Fatal("user should be active")
	}
}
