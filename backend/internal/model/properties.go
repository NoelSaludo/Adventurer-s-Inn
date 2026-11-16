package model

import (
	"time"

	"github.com/google/uuid"
)

type Property struct {
	ID           int
	PropertyID   uuid.UUID
	ManagerID    int
	Title        string
	Description  string
	Address      string
	Rate         float64
	Amenties     []string
	Availability bool
	Occupancy    int
	TPReference  string
	ImagesURL    []string
	CreatedAt    time.Time
}
