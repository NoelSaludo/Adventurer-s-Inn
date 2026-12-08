package model

import "time"

type ReservationRequestDB struct {
	ID                int64     `json:"id"`
	ReservationID     int64     `json:"reservation_id"`
	Source            string    `json:"source"`
	ExternalRequestID string    `json:"external_request_id"`
	RequestText       string    `json:"request_text"`
	CreatedAt         time.Time `json:"created_at"`
}
