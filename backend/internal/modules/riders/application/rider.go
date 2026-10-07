package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/ports"
)

type RiderService struct {
	riderRepo ports.RiderRepository
}

func NewRiderService(riderRepo ports.RiderRepository) *RiderService {
	return &RiderService{
		riderRepo: riderRepo,
	}
}

func (s *RiderService) CreateRider(
	ctx context.Context,
	userID uuid.UUID,
	vehicleType *string,
	vehicleNumber *string,
) (domain.Rider, error) {
	rider := domain.Rider{
		ID:            uuid.New(),
		UserID:        userID,
		VehicleType:   vehicleType,
		VehicleNumber: vehicleNumber,
		Status:        domain.RiderStatusOffline,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.riderRepo.Create(ctx, rider); err != nil {
		return domain.Rider{}, fmt.Errorf("create rider: %w", err)
	}

	return rider, nil
}

func (s *RiderService) GetRider(
	ctx context.Context,
	userID uuid.UUID,
) (domain.Rider, error) {
	rider, err := s.riderRepo.GetByUserID(ctx, userID)
	if err != nil {
		return domain.Rider{}, fmt.Errorf("get rider: %w", err)
	}

	return rider, nil
}

func (s *RiderService) GetRiderID(
	ctx context.Context,
	userID uuid.UUID,
) (uuid.UUID, error) {
	rider, err := s.riderRepo.GetByUserID(ctx, userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("get rider: %w", err)
	}

	return rider.ID, nil
}

func (s *RiderService) UpdateRider(
	ctx context.Context,
	rider domain.Rider,
) (domain.Rider, error) {
	if rider.Status != domain.RiderStatusOffline &&
		rider.Status != domain.RiderStatusOnline &&
		rider.Status != domain.RiderStatusBusy {
		return domain.Rider{}, fmt.Errorf("invalid rider status")
	}

	if err := s.riderRepo.Update(ctx, rider); err != nil {
		return domain.Rider{}, fmt.Errorf("update rider: %w", err)
	}

	return rider, nil
}

func (s *RiderService) UpdateRiderStatus(
	ctx context.Context,
	userID uuid.UUID,
	status string,
) (domain.Rider, error) {
	if status != domain.RiderStatusOffline &&
		status != domain.RiderStatusOnline &&
		status != domain.RiderStatusBusy {
		return domain.Rider{}, fmt.Errorf("invalid rider status")
	}

	rider, err := s.riderRepo.GetByUserID(ctx, userID)
	if err != nil {
		return domain.Rider{}, fmt.Errorf("get rider: %w", err)
	}

	rider.Status = status
	rider.UpdatedAt = time.Now()

	if err := s.riderRepo.Update(ctx, rider); err != nil {
		return domain.Rider{}, fmt.Errorf("update rider status: %w", err)
	}

	return rider, nil
}
