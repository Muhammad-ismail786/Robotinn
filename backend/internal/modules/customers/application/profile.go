package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/domain"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/ports"
)

type ProfileService struct {
	profileRepo ports.ProfileRepository
}

func NewProfileService(
	profileRepo ports.ProfileRepository,
) *ProfileService {
	return &ProfileService{
		profileRepo: profileRepo,
	}
}

func (s *ProfileService) CreateProfile(
	ctx context.Context,
	userID uuid.UUID,
	firstName *string,
	lastName *string,
	phone *string,
	dateOfBirth *time.Time,
	gender *string,
	profileImage *string,
	address *string,
	bio *string,
) (domain.Profile, error) {
	profile := domain.Profile{
		ID:           uuid.New(),
		UserID:       userID,
		FirstName:    firstName,
		LastName:     lastName,
		Phone:        phone,
		DateOfBirth:  dateOfBirth,
		Gender:       gender,
		ProfileImage: profileImage,
		Address:      address,
		Bio:          bio,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.profileRepo.Create(ctx, profile); err != nil {
		return domain.Profile{}, fmt.Errorf("create profile: %w", err)
	}

	return profile, nil
}

func (s *ProfileService) GetProfile(
	ctx context.Context,
	userID uuid.UUID,
) (domain.Profile, error) {
	profile, err := s.profileRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, ports.ErrProfileNotFound) {
			return domain.Profile{}, err
		}

		return domain.Profile{}, fmt.Errorf("get profile: %w", err)
	}

	return profile, nil
}

func (s *ProfileService) UpdateProfile(
	ctx context.Context,
	userID uuid.UUID,
	firstName *string,
	lastName *string,
	phone *string,
	dateOfBirth *time.Time,
	gender *string,
	profileImage *string,
	address *string,
	bio *string,
) (domain.Profile, error) {
	profile, err := s.profileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return domain.Profile{}, fmt.Errorf("get profile before update: %w", err)
	}

	profile.FirstName = firstName
	profile.LastName = lastName
	profile.Phone = phone
	profile.DateOfBirth = dateOfBirth
	profile.Gender = gender
	profile.ProfileImage = profileImage
	profile.Address = address
	profile.Bio = bio
	profile.UpdatedAt = time.Now()

	if err := s.profileRepo.Update(ctx, profile); err != nil {
		return domain.Profile{}, fmt.Errorf("update profile: %w", err)
	}

	return profile, nil
}
