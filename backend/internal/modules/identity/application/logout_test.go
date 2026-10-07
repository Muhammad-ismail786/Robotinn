package application

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/ports"
)

type fakeRefreshTokenRepository struct {
	token   ports.RefreshToken
	revoked bool
}

func (f *fakeRefreshTokenRepository) Create(
	ctx context.Context,
	token ports.RefreshToken,
) error {
	f.token = token
	return nil
}

func (f *fakeRefreshTokenRepository) GetByTokenHash(
	ctx context.Context,
	tokenHash string,
) (ports.RefreshToken, error) {
	return f.token, nil
}

func (f *fakeRefreshTokenRepository) Revoke(
	ctx context.Context,
	id uuid.UUID,
	replacedByTokenID *uuid.UUID,
) error {
	f.revoked = true
	return nil
}

func TestLogoutUseCase(t *testing.T) {
	tokenID := uuid.New()
	userID := uuid.New()

	repo := &fakeRefreshTokenRepository{
		token: ports.RefreshToken{
			ID:        tokenID,
			UserID:    userID,
			TokenHash: "test-token-hash",
			ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
		},
	}

	useCase := NewLogoutUseCase(repo)

	err := useCase.Execute(
		context.Background(),
		"test-refresh-token",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !repo.revoked {
		t.Fatal("refresh token should be revoked")
	}
}

var _ = domain.User{}
