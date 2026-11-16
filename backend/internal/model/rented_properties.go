package model

import (
	"time"

	"github.com/google/uuid"
)

type RentedPropertyDB struct {
	Id         int
	RentId     uuid.UUID
	PropertyId int
	TravelerId int
	RentedAt   time.Time
	CheckinAt  time.Time
	CheckoutAt time.Time
	CreatedAt  time.Time
}
