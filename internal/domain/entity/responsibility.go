package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	Assigned       = "assigned"
	Unassigned     = "unassigned"
	PendingReceipt = "pending"
)

// Responsibility 只记录业务对象的主责关系。待接收时 OwnerID 指向指定接收人。
type Responsibility struct {
	ID           uuid.UUID `gorm:"primaryKey"`
	ResourceType string
	ResourceID   uuid.UUID
	OrgID        uuid.UUID
	OwnerID      *uuid.UUID
	CreatedBy    uuid.UUID
	Status       string
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Responsibility) TableName() string { return "crm_responsibilities" }

// ResponsibilityChange 每次变更追加一条结果快照，原始登记人不随交接改变。
type ResponsibilityChange struct {
	ResponsibilityID uuid.UUID `gorm:"primaryKey"`
	Version          int64     `gorm:"primaryKey;autoIncrement:false"`
	Action           string
	OrgID            uuid.UUID
	OwnerID          *uuid.UUID
	ActorID          uuid.UUID
	RequestID        string
	CreatedAt        time.Time
}

func (ResponsibilityChange) TableName() string { return "crm_responsibility_changes" }
