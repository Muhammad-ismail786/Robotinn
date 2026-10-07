package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	RiderStatusOffline = "offline"
	RiderStatusOnline  = "online"
	RiderStatusBusy    = "busy"
)

type Rider struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	VehicleType   *string
	VehicleNumber *string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
