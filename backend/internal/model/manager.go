package model

import (
	"time"
)

type ManagerDB struct {
	id        int
	uuid      string
	firstName string
	lastName  string
	createdAt time.Time
}

func (m *ManagerDB) ManagerDB(
	id int,
	uuid string,
	firstName string,
	lastName string,
	createdAt time.Time) *ManagerDB {
	m.id = id
	m.uuid = uuid
	m.firstName = firstName
	m.lastName = lastName
	m.createdAt = createdAt
	return m
}

func (m *ManagerDB) GetID() int              { return m.id }
func (m *ManagerDB) GetUUID() string         { return m.uuid }
func (m *ManagerDB) GetFirstName() string    { return m.firstName }
func (m *ManagerDB) GetLastName() string     { return m.lastName }
func (m *ManagerDB) GetCreatedAt() time.Time { return m.createdAt }

func (m *ManagerDB) SetID(id int)                     { m.id = id }
func (m *ManagerDB) SetUUID(uuid string)              { m.uuid = uuid }
func (m *ManagerDB) SetFirstName(firstName string)    { m.firstName = firstName }
func (m *ManagerDB) SetLastName(lastName string)      { m.lastName = lastName }
func (m *ManagerDB) SetCreatedAt(createdAt time.Time) { m.createdAt = createdAt }
