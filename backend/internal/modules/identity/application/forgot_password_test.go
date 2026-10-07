package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type fakeOTPRepository struct {
	otp ports.OTPCode
}

func (f *fakeOTPRepository) Create(
	ctx context.Context,
	otp ports.OTPCode,
) error {
	f.otp = otp
	return nil
}

func (f *fakeOTPRepository) GetLatestValid(
	ctx context.Context,
	userID uuid.UUID,
	purpose string,
) (ports.OTPCode, error) {
	return f.otp, nil
}

func (f *fakeOTPRepository) Consume(
	ctx context.Context,
	id uuid.UUID,
) error {
	return nil
}

func (f *fakeOTPRepository) IncrementAttempts(
	ctx context.Context,
	id uuid.UUID,
) error {
	return nil
}

func TestForgotPasswordUseCase(t *testing.T) {
	email := "test@robotinn.com"

	user := domain.User{
		ID:        uuid.New(),
		Email:     &email,
		FirstName: "Muhammad",
		IsActive:  true,
	}

	userRepo := &fakeUserRepository{
		user: user,
	}

	otpRepo := &fakeOTPRepository{}

	useCase := NewForgotPasswordUseCase(
		userRepo,
		otpRepo,
	)

	before := time.Now().UTC()

	otp, err := useCase.Execute(
		context.Background(),
		email,
	)

	if err != nil {
		t.Fatal(err)
	}

	after := time.Now().UTC()

	if len(otp) != 6 {
		t.Fatalf("OTP should contain 6 digits, got %d", len(otp))
	}

	if otpRepo.otp.UserID != user.ID {
		t.Fatal("OTP user ID is incorrect")
	}

	if otpRepo.otp.Purpose != PasswordResetPurpose {
		t.Fatal("OTP purpose is incorrect")
	}

	if otpRepo.otp.CodeHash == "" {
		t.Fatal("OTP hash should not be empty")
	}

	if otpRepo.otp.CodeHash == otp {
		t.Fatal("OTP should be stored as a hash")
	}

	if otpRepo.otp.ExpiresAt.Before(
		before.Add(9 * time.Minute),
	) {
		t.Fatal("OTP expiry is too short")
	}

	if otpRepo.otp.ExpiresAt.After(
		after.Add(11 * time.Minute),
	) {
		t.Fatal("OTP expiry is too long")
	}

	if otpRepo.otp.Attempts != 0 {
		t.Fatal("OTP attempts should start at zero")
	}
}
