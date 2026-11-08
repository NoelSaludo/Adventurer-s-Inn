package model

import (
	"time"
)

type TravelerDB struct {
	id              int
	uuid            string
	firstName       string
	lastName        string
	physicalAddress string
	phoneNumber     string
	createdAt       time.Time
}

func (t *TravelerDB) TravelerDB(
	id int,
	uuid string,
	firstName string,
	lastName string,
	physicalAddress string,
	phoneNumber string,
	createdAt time.Time) *TravelerDB {
	t.id = id
	t.uuid = uuid
	t.firstName = firstName
	t.lastName = lastName
	t.physicalAddress = physicalAddress
	t.phoneNumber = phoneNumber
	t.createdAt = createdAt
	return t
}

func (t *TravelerDB) GetID() int                 { return t.id }
func (t *TravelerDB) GetUUID() string            { return t.uuid }
func (t *TravelerDB) GetFirstName() string       { return t.firstName }
func (t *TravelerDB) GetLastName() string        { return t.lastName }
func (t *TravelerDB) GetPhysicalAddress() string { return t.physicalAddress }
func (t *TravelerDB) GetPhoneNumber() string     { return t.phoneNumber }
func (t *TravelerDB) GetCreatedAt() time.Time    { return t.createdAt }

func (t *TravelerDB) SetID(id int)                      { t.id = id }
func (t *TravelerDB) SetUUID(uuid string)               { t.uuid = uuid }
func (t *TravelerDB) SetFirstName(firstName string)     { t.firstName = firstName }
func (t *TravelerDB) SetLastName(lastName string)       { t.lastName = lastName }
func (t *TravelerDB) SetPhysicalAddress(address string) { t.physicalAddress = address }
func (t *TravelerDB) SetPhoneNumber(phone string)       { t.phoneNumber = phone }
func (t *TravelerDB) SetCreatedAt(createdAt time.Time)  { t.createdAt = createdAt }
