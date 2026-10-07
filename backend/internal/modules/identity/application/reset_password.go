package application

import (
	"context"
	"fmt"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type ResetPasswordUseCase struct {
	users ports.UserRepository
	otps  ports.OTPRepository
}

func NewResetPasswordUseCase(
	users ports.UserRepository,
	otps ports.OTPRepository,
) *ResetPasswordUseCase {
	return &ResetPasswordUseCase{
		users: users,
		otps:  otps,
	}
}

func (u *ResetPasswordUseCase) Execute(
	ctx context.Context,
	email string,
	otp string,
	newPassword string,
) error {

	user, err := u.users.GetByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	storedOTP, err := u.otps.GetLatestValid(
		ctx,
		user.ID,
		PasswordResetPurpose,
	)
	if err != nil {
		return fmt.Errorf("get otp: %w", err)
	}

	if storedOTP.Attempts >= 5 {
		return fmt.Errorf("too many otp attempts")
	}

	if !domain.VerifyOTP(otp, storedOTP.CodeHash) {
		if err := u.otps.IncrementAttempts(
			ctx,
			storedOTP.ID,
		); err != nil {
			return fmt.Errorf("increment otp attempts: %w", err)
		}

		return fmt.Errorf("invalid otp")
	}

	passwordHash, err := domain.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	if err := u.users.UpdatePassword(
		ctx,
		user.ID,
		passwordHash,
	); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	if err := u.otps.Consume(
		ctx,
		storedOTP.ID,
	); err != nil {
		return fmt.Errorf("consume otp: %w", err)
	}

	return nil
}
