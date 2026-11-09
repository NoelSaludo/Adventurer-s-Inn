package model

import (
	"time"

	"github.com/google/uuid"
)

type TravelerDB struct {
	Id              int
	Uuid            uuid.UUID
	FirstName       string
	LastName        string
	PhysicalAddress string
	PhoneNumber     string
	CreatedAt       time.Time
}
