package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	OrderStatusPending   = "pending"
	OrderStatusAssigned  = "assigned"
	OrderStatusPickedUp  = "picked_up"
	OrderStatusOnTheWay  = "on_the_way"
	OrderStatusDelivered = "delivered"
	OrderStatusCancelled = "cancelled"
)

type Order struct {
	ID                uuid.UUID
	CustomerID        uuid.UUID
	PickupAddressID   *uuid.UUID
	DeliveryAddressID *uuid.UUID
	RiderID           *uuid.UUID
	Status            string
	Notes             *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
