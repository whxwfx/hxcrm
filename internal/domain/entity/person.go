package entity

import (
	"time"

	"github.com/google/uuid"
)

type Person struct {
	DirectoryRecord `gorm:"embedded"`
	Source          string
}

func (Person) TableName() string { return "crm_people" }

type Contact struct {
	ID        uuid.UUID
	PersonID  uuid.UUID
	Channel   string
	Value     string
	Purpose   string
	Source    string
	Preferred bool
	Refused   bool
	ExpiresAt time.Time
	ActorID   uuid.UUID
	UpdatedAt time.Time
	Version   int64
}

func (Contact) TableName() string { return "crm_contacts" }

// ContactPreference 仅保留偏好变更，不复制联系方式原文。
type ContactPreference struct {
	ContactID uuid.UUID `gorm:"primaryKey"`
	Version   int64     `gorm:"primaryKey;autoIncrement:false"`
	Preferred bool
	Refused   bool
	ActorID   uuid.UUID
	RequestID string
	CreatedAt time.Time
}

func (ContactPreference) TableName() string { return "crm_contact_preferences" }

type Affiliation struct {
	Period     `gorm:"embedded"`
	PersonID   uuid.UUID
	Department string
	Title      string
}

func (Affiliation) TableName() string { return "crm_affiliations" }

type DecisionRole struct {
	ID            uuid.UUID
	AffiliationID uuid.UUID
	BusinessLine  string
	Role          string
	Evidence      string
	ActorID       uuid.UUID
	CreatedAt     time.Time
}

func (DecisionRole) TableName() string { return "crm_decision_roles" }
