package model

import (
	"time"

	"github.com/google/uuid"
)

type ManagerDB struct {
	Id        int
	Uuid      uuid.UUID
	FirstName string
	LastName  string
	CreatedAt time.Time
}
