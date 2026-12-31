package entity

import (
	"time"

	"github.com/google/uuid"
)

// DirectoryRecord 的 owner 取自创建会话，org 为业务所属区域。
type DirectoryRecord struct {
	ID        uuid.UUID `gorm:"primaryKey"`
	OrgID     uuid.UUID
	OwnerID   uuid.UUID
	Name      string
	CreatedAt time.Time
}

type Business struct {
	DirectoryRecord `gorm:"embedded"`
	Code            string
	PhoneLocked     bool
	AddressLocked   bool
	Address         string
	Phone           string
	Status          string
	Version         int64
	UpdatedAt       time.Time
}

func (Business) TableName() string { return "crm_businesses" }

type BusinessRevision struct {
	BusinessID uuid.UUID `gorm:"primaryKey"`
	Version    int64     `gorm:"primaryKey;autoIncrement:false"`
	Name       string
	Address    string
	Phone      string
	Status     string
	Evidence   string
	ActorID    uuid.UUID
	RequestID  string
	BatchID    *uuid.UUID
	RowNo      *int
	CreatedAt  time.Time
}

func (BusinessRevision) TableName() string { return "crm_business_revisions" }

type Qualification struct {
	ID         uuid.UUID
	BusinessID uuid.UUID
	Kind       string
	Number     string
	Evidence   string
	ValidFrom  time.Time
	ValidUntil *time.Time
	ActorID    uuid.UUID
	CreatedAt  time.Time
}

func (Qualification) TableName() string { return "crm_qualifications" }

type Location struct {
	DirectoryRecord `gorm:"embedded"`
	Address         string
}

func (Location) TableName() string { return "crm_locations" }

// Period 的结束日为首个不再有效的自然日。
type Period struct {
	ID         uuid.UUID `gorm:"primaryKey"`
	BusinessID uuid.UUID
	StartDate  time.Time
	EndDate    *time.Time
	Evidence   string
	ActorID    uuid.UUID
	EndedBy    *uuid.UUID
	CreatedAt  time.Time
}

type Operation struct {
	Period     `gorm:"embedded"`
	LocationID uuid.UUID
}

func (Operation) TableName() string { return "crm_operations" }
