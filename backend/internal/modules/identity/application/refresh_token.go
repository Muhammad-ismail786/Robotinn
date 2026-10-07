package application

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
	platformauth "github.com/muhammad-ismail786/robotinn/backend/internal/platform/auth"
)

type RefreshTokenUseCase struct {
	refreshTokens ports.RefreshTokenRepository
}

func NewRefreshTokenUseCase(
	refreshTokens ports.RefreshTokenRepository,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		refreshTokens: refreshTokens,
	}
}

func (u *RefreshTokenUseCase) Create(
	ctx context.Context,
	userID uuid.UUID,
) (string, error) {

	token, tokenHash, err := platformauth.GenerateRefreshToken()
	if err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}

	refreshToken := ports.RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(30 * 24 * time.Hour).Unix(),
	}

	if err := u.refreshTokens.Create(ctx, refreshToken); err != nil {
		return "", fmt.Errorf("save refresh token: %w", err)
	}

	return token, nil
}

func (u *RefreshTokenUseCase) Refresh(
	ctx context.Context,
	refreshToken string,
	jwtSecret string,
) (string, string, error) {

	tokenHashBytes := sha256.Sum256([]byte(refreshToken))
	tokenHash := base64.RawURLEncoding.EncodeToString(tokenHashBytes[:])

	storedToken, err := u.refreshTokens.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return "", "", fmt.Errorf("get refresh token: %w", err)
	}

	if storedToken.RevokedAt != nil {
		return "", "", fmt.Errorf("refresh token has been revoked")
	}

	if time.Now().UTC().Unix() >= storedToken.ExpiresAt {
		return "", "", fmt.Errorf("refresh token has expired")
	}

	accessToken, err := platformauth.GenerateAccessToken(
		storedToken.UserID,
		jwtSecret,
	)
	if err != nil {
		return "", "", fmt.Errorf("generate access token: %w", err)
	}

	newRefreshToken, newRefreshTokenHash, err :=
		platformauth.GenerateRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}

	newToken := ports.RefreshToken{
		ID:        uuid.New(),
		UserID:    storedToken.UserID,
		TokenHash: newRefreshTokenHash,
		ExpiresAt: time.Now().UTC().Add(30 * 24 * time.Hour).Unix(),
	}

	if err := u.refreshTokens.Create(ctx, newToken); err != nil {
		return "", "", fmt.Errorf("save new refresh token: %w", err)
	}

	if err := u.refreshTokens.Revoke(
		ctx,
		storedToken.ID,
		&newToken.ID,
	); err != nil {
		return "", "", fmt.Errorf("revoke old refresh token: %w", err)
	}

	return accessToken, newRefreshToken, nil
}
