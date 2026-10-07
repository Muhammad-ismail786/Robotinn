package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/ports"
)

type AddressService struct {
	addressRepo ports.AddressRepository
}

func NewAddressService(
	addressRepo ports.AddressRepository,
) *AddressService {
	return &AddressService{
		addressRepo: addressRepo,
	}
}

func (s *AddressService) CreateAddress(
	ctx context.Context,
	userID uuid.UUID,
	label *string,
	addressLine string,
	city string,
	area *string,
	latitude *float64,
	longitude *float64,
	isDefault bool,
) (domain.Address, error) {
	address := domain.Address{
		ID:          uuid.New(),
		UserID:      userID,
		Label:       label,
		AddressLine: addressLine,
		City:        city,
		Area:        area,
		Latitude:    latitude,
		Longitude:   longitude,
		IsDefault:   isDefault,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.addressRepo.Create(ctx, address); err != nil {
		return domain.Address{}, fmt.Errorf("create address: %w", err)
	}

	return address, nil
}

func (s *AddressService) GetAddress(
	ctx context.Context,
	userID, addressID uuid.UUID,
) (domain.Address, error) {
	address, err := s.addressRepo.GetByID(ctx, userID, addressID)
	if err != nil {
		return domain.Address{}, fmt.Errorf("get address: %w", err)
	}

	return address, nil
}

func (s *AddressService) ListAddresses(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.Address, error) {
	addresses, err := s.addressRepo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list addresses: %w", err)
	}

	return addresses, nil
}

func (s *AddressService) UpdateAddress(
	ctx context.Context,
	userID, addressID uuid.UUID,
	label *string,
	addressLine string,
	city string,
	area *string,
	latitude *float64,
	longitude *float64,
	isDefault bool,
) (domain.Address, error) {
	address, err := s.addressRepo.GetByID(ctx, userID, addressID)
	if err != nil {
		return domain.Address{}, fmt.Errorf("get address before update: %w", err)
	}

	address.Label = label
	address.AddressLine = addressLine
	address.City = city
	address.Area = area
	address.Latitude = latitude
	address.Longitude = longitude
	address.IsDefault = isDefault
	address.UpdatedAt = time.Now()

	if err := s.addressRepo.Update(ctx, address); err != nil {
		return domain.Address{}, fmt.Errorf("update address: %w", err)
	}

	return address, nil
}

func (s *AddressService) DeleteAddress(
	ctx context.Context,
	userID, addressID uuid.UUID,
) error {
	if err := s.addressRepo.Delete(ctx, userID, addressID); err != nil {
		return fmt.Errorf("delete address: %w", err)
	}

	return nil
}
