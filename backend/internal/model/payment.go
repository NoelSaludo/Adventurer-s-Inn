package model

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	Id              int
	Uuid            uuid.UUID
	RentedID        int
	PaymentProvider string
	PaymentMethod   string
	Amount          float64
	Discount        float64
	Status          string
	UpdatedAt       time.Time
	CreatedAt       time.Time
}
