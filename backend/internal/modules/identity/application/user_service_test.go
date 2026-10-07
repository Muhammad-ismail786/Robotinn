package application

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
)

type fakeUserRepository struct {
	user domain.User
}

func (f *fakeUserRepository) Create(
	ctx context.Context,
	user domain.User,
) error {
	f.user = user
	return nil
}

func (f *fakeUserRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.User, error) {
	return f.user, nil
}

func (f *fakeUserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	return f.user, nil
}

func (f *fakeUserRepository) GetByPhone(
	ctx context.Context,
	phone string,
) (domain.User, error) {
	return f.user, nil
}

func TestRegisterUseCase(t *testing.T) {
	repo := &fakeUserRepository{}

	useCase := NewRegisterUseCase(repo)

	user, err := useCase.Execute(
		context.Background(),
		"test@robotinn.com",
		"+923001234567",
		"Password123!",
		"Muhammad",
		"Ismail",
	)

	if err != nil {
		t.Fatal(err)
	}

	if user.Email == nil || *user.Email != "test@robotinn.com" {
		t.Fatal("email was not created correctly")
	}

	if user.PasswordHash == nil {
		t.Fatal("password hash was not created")
	}

	if !domain.VerifyPassword("Password123!", *user.PasswordHash) {
		t.Fatal("password hash verification failed")
	}

	if !user.IsActive {
		t.Fatal("user should be active")
	}
}
func (f *fakeUserRepository) UpdatePassword(
	ctx context.Context,
	userID uuid.UUID,
	passwordHash string,
) error {
	f.user.PasswordHash = &passwordHash
	return nil
}
