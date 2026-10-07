package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

const PasswordResetPurpose = "password_reset"

type ForgotPasswordUseCase struct {
	users ports.UserRepository
	otps  ports.OTPRepository
}

func NewForgotPasswordUseCase(
	users ports.UserRepository,
	otps ports.OTPRepository,
) *ForgotPasswordUseCase {
	return &ForgotPasswordUseCase{
		users: users,
		otps:  otps,
	}
}

func (u *ForgotPasswordUseCase) Execute(
	ctx context.Context,
	email string,
) (string, error) {

	user, err := u.users.GetByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("get user: %w", err)
	}

	otp, err := domain.GenerateOTP()
	if err != nil {
		return "", fmt.Errorf("generate otp: %w", err)
	}

	otpHash := domain.HashOTP(otp)

	otpCode := ports.OTPCode{
		ID:        uuid.New(),
		UserID:    user.ID,
		CodeHash:  otpHash,
		Purpose:   PasswordResetPurpose,
		ExpiresAt: time.Now().UTC().Add(10 * time.Minute),
		Attempts:  0,
	}

	if err := u.otps.Create(ctx, otpCode); err != nil {
		return "", fmt.Errorf("save otp: %w", err)
	}

	return otp, nil
}
