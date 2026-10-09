package domain

import (
	"time"

	"github.com/google/uuid"
)

type RiderLocation struct {
	ID        uuid.UUID
	RiderID   uuid.UUID
	Latitude  float64
	Longitude float64
	UpdatedAt time.Time
}
