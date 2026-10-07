package domain

import (
	"time"

	"github.com/google/uuid"
)

type Address struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Label       *string
	AddressLine string
	City        string
	Area        *string
	Latitude    *float64
	Longitude   *float64
	IsDefault   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
