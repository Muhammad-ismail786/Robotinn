package domain

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	FirstName    *string
	LastName     *string
	Phone        *string
	DateOfBirth  *time.Time
	Gender       *string
	ProfileImage *string
	Address      *string
	Bio          *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
