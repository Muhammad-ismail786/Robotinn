package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type verifyOTPRepository struct {
	otp           ports.OTPCode
	attempts      int
	incrementedID uuid.UUID
}

func (f *verifyOTPRepository) Create(
	ctx context.Context,
	otp ports.OTPCode,
) error {
	f.otp = otp
	return nil
}

func (f *verifyOTPRepository) GetLatestValid(
	ctx context.Context,
	userID uuid.UUID,
	purpose string,
) (ports.OTPCode, error) {
	return f.otp, nil
}

func (f *verifyOTPRepository) Consume(
	ctx context.Context,
	id uuid.UUID,
) error {
	return nil
}

func (f *verifyOTPRepository) IncrementAttempts(
	ctx context.Context,
	id uuid.UUID,
) error {
	f.attempts++
	f.incrementedID = id
	return nil
}

func TestVerifyResetOTPUseCase(t *testing.T) {
	email := "test@robotinn.com"
	otp := "174356"

	user := domain.User{
		ID:        uuid.New(),
		Email:     &email,
		FirstName: "Muhammad",
		IsActive:  true,
	}

	otpCode := ports.OTPCode{
		ID:         uuid.New(),
		UserID:     user.ID,
		CodeHash:   domain.HashOTP(otp),
		Purpose:    PasswordResetPurpose,
		ExpiresAt:  time.Now().UTC().Add(10 * time.Minute),
		Attempts:   0,
		ConsumedAt: nil,
	}

	userRepo := &fakeUserRepository{
		user: user,
	}

	otpRepo := &verifyOTPRepository{
		otp: otpCode,
	}

	useCase := NewVerifyResetOTPUseCase(
		userRepo,
		otpRepo,
	)

	err := useCase.Execute(
		context.Background(),
		email,
		otp,
	)

	if err != nil {
		t.Fatal(err)
	}

	if otpRepo.attempts != 0 {
		t.Fatal("valid OTP should not increment attempts")
	}
}

func TestVerifyResetOTPUseCaseInvalidOTP(t *testing.T) {
	email := "test@robotinn.com"

	user := domain.User{
		ID:        uuid.New(),
		Email:     &email,
		FirstName: "Muhammad",
		IsActive:  true,
	}

	otpCode := ports.OTPCode{
		ID:         uuid.New(),
		UserID:     user.ID,
		CodeHash:   domain.HashOTP("174356"),
		Purpose:    PasswordResetPurpose,
		ExpiresAt:  time.Now().UTC().Add(10 * time.Minute),
		Attempts:   0,
		ConsumedAt: nil,
	}

	userRepo := &fakeUserRepository{
		user: user,
	}

	otpRepo := &verifyOTPRepository{
		otp: otpCode,
	}

	useCase := NewVerifyResetOTPUseCase(
		userRepo,
		otpRepo,
	)

	err := useCase.Execute(
		context.Background(),
		email,
		"000000",
	)

	if err == nil {
		t.Fatal("invalid OTP should return an error")
	}

	if otpRepo.attempts != 1 {
		t.Fatalf(
			"invalid OTP should increment attempts to 1, got %d",
			otpRepo.attempts,
		)
	}

	if otpRepo.incrementedID != otpCode.ID {
		t.Fatal("wrong OTP ID was incremented")
	}
}
