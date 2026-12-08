package model

import (
	"time"

	"github.com/google/uuid"
)

type RentedPropertyDB struct {
	Id         int64     `json:"id"`
	RentId     uuid.UUID `json:"rent_id"`
	PropertyId int       `json:"property_id"`
	TravelerId int       `json:"traveler_id"`
	RentedAt   time.Time `json:"rented_at"`
	CheckinAt  time.Time `json:"checkin_at"`
	CheckoutAt time.Time `json:"checkout_at"`
	CreatedAt  time.Time `json:"created_at"`
}
