package application

import (
	"context"
	"fmt"
	"time"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type VerifyResetOTPUseCase struct {
	users ports.UserRepository
	otps  ports.OTPRepository
}

func NewVerifyResetOTPUseCase(
	users ports.UserRepository,
	otps ports.OTPRepository,
) *VerifyResetOTPUseCase {
	return &VerifyResetOTPUseCase{
		users: users,
		otps:  otps,
	}
}

func (u *VerifyResetOTPUseCase) Execute(
	ctx context.Context,
	email string,
	otp string,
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

	if time.Now().UTC().After(storedOTP.ExpiresAt) {
		return fmt.Errorf("otp has expired")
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

	return nil
}
