package application

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type LogoutUseCase struct {
	refreshTokens ports.RefreshTokenRepository
}

func NewLogoutUseCase(
	refreshTokens ports.RefreshTokenRepository,
) *LogoutUseCase {
	return &LogoutUseCase{
		refreshTokens: refreshTokens,
	}
}

func (u *LogoutUseCase) Execute(
	ctx context.Context,
	refreshToken string,
) error {

	tokenHashBytes := sha256.Sum256([]byte(refreshToken))

	tokenHash := base64.RawURLEncoding.EncodeToString(
		tokenHashBytes[:],
	)

	storedToken, err := u.refreshTokens.GetByTokenHash(
		ctx,
		tokenHash,
	)
	if err != nil {
		return fmt.Errorf("get refresh token: %w", err)
	}

	if storedToken.RevokedAt != nil {
		return fmt.Errorf("refresh token has already been revoked")
	}

	if err := u.refreshTokens.Revoke(
		ctx,
		storedToken.ID,
		nil,
	); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}
