package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type resetPasswordUserRepository struct {
	user domain.User
}

func (f *resetPasswordUserRepository) Create(
	ctx context.Context,
	user domain.User,
) error {
	f.user = user
	return nil
}

func (f *resetPasswordUserRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.User, error) {
	return f.user, nil
}

func (f *resetPasswordUserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	return f.user, nil
}

func (f *resetPasswordUserRepository) GetByPhone(
	ctx context.Context,
	phone string,
) (domain.User, error) {
	return f.user, nil
}

func (f *resetPasswordUserRepository) UpdatePassword(
	ctx context.Context,
	userID uuid.UUID,
	passwordHash string,
) error {
	f.user.PasswordHash = &passwordHash
	return nil
}

type resetPasswordOTPRepository struct {
	otp      ports.OTPCode
	consumed bool
}

func (f *resetPasswordOTPRepository) Create(
	ctx context.Context,
	otp ports.OTPCode,
) error {
	f.otp = otp
	return nil
}

func (f *resetPasswordOTPRepository) GetLatestValid(
	ctx context.Context,
	userID uuid.UUID,
	purpose string,
) (ports.OTPCode, error) {
	return f.otp, nil
}

func (f *resetPasswordOTPRepository) Consume(
	ctx context.Context,
	id uuid.UUID,
) error {
	f.consumed = true
	return nil
}

func (f *resetPasswordOTPRepository) IncrementAttempts(
	ctx context.Context,
	id uuid.UUID,
) error {
	return nil
}

func TestResetPasswordUseCase(t *testing.T) {
	email := "test@robotinn.com"
	otp := "174356"
	newPassword := "NewPassword123!"

	user := domain.User{
		ID:        uuid.New(),
		Email:     &email,
		FirstName: "Muhammad",
		IsActive:  true,
	}

	otpCode := ports.OTPCode{
		ID:        uuid.New(),
		UserID:    user.ID,
		CodeHash:  domain.HashOTP(otp),
		Purpose:   PasswordResetPurpose,
		ExpiresAt: time.Now().UTC().Add(10 * time.Minute),
		Attempts:  0,
	}

	userRepo := &resetPasswordUserRepository{
		user: user,
	}

	otpRepo := &resetPasswordOTPRepository{
		otp: otpCode,
	}

	useCase := NewResetPasswordUseCase(
		userRepo,
		otpRepo,
	)

	err := useCase.Execute(
		context.Background(),
		email,
		otp,
		newPassword,
	)

	if err != nil {
		t.Fatal(err)
	}

	if userRepo.user.PasswordHash == nil {
		t.Fatal("password hash should be updated")
	}

	if !domain.VerifyPassword(
		newPassword,
		*userRepo.user.PasswordHash,
	) {
		t.Fatal("new password hash verification failed")
	}

	if !otpRepo.consumed {
		t.Fatal("OTP should be consumed after password reset")
	}
}
