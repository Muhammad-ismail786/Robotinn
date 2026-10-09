package application

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/ports"
)

type LocationService struct {
	locationRepository ports.RiderLocationRepository
}

func NewLocationService(
	locationRepository ports.RiderLocationRepository,
) *LocationService {
	return &LocationService{
		locationRepository: locationRepository,
	}
}

func (s *LocationService) UpdateRiderLocation(
	ctx context.Context,
	riderID uuid.UUID,
	latitude float64,
	longitude float64,
) error {
	if latitude < -90 || latitude > 90 {
		return errors.New("invalid latitude")
	}

	if longitude < -180 || longitude > 180 {
		return errors.New("invalid longitude")
	}

	location, err := s.locationRepository.GetByRiderID(ctx, riderID)
	if err != nil {
		if err.Error() == "rider location not found" {
			location = domain.RiderLocation{
				ID:        uuid.New(),
				RiderID:   riderID,
				Latitude:  latitude,
				Longitude: longitude,
				UpdatedAt: time.Now(),
			}

			return s.locationRepository.Create(ctx, location)
		}

		return err
	}

	location.Latitude = latitude
	location.Longitude = longitude
	location.UpdatedAt = time.Now()

	return s.locationRepository.Update(ctx, location)
}
