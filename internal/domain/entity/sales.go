package entity

import (
	"time"

	"github.com/google/uuid"
)

type SalesLine struct {
	ID        uuid.UUID
	OrgID     uuid.UUID
	Name      string
	Sources   []string `gorm:"serializer:json"`
	Stages    []string `gorm:"serializer:json"`
	ActorID   uuid.UUID
	RequestID string
	CreatedAt time.Time
}

func (SalesLine) TableName() string { return "crm_sales_lines" }

type SalesLead struct {
	ID         uuid.UUID
	BusinessID uuid.UUID
	LineID     uuid.UUID
	OrgID      uuid.UUID
	OwnerID    *uuid.UUID
	Source     string
	BatchID    *uuid.UUID
	RowNo      *int
	State      string
	Round      int
	Assessment string
	ResumeWhen string
	Version    int64
	CreatedAt  time.Time
}

func (SalesLead) TableName() string { return "crm_sales_leads" }

type Opportunity struct {
	ID               uuid.UUID
	BusinessID       uuid.UUID
	LineID           uuid.UUID
	ResponsibilityID uuid.UUID
	LeadID           *uuid.UUID
	PreviousID       *uuid.UUID
	Needs            string
	DecisionChain    string
	Stage            string
	State            string
	NextStep         string
	AmountCents      int64
	Probability      int
	ExpectedAt       *time.Time
	ReviewAt         *time.Time
	Reason           string
	Evidence         string
	Version          int64
	CreatedAt        time.Time
	Assignment       Responsibility `gorm:"foreignKey:ResponsibilityID"`
}

func (Opportunity) TableName() string { return "crm_opportunities" }

type Customer struct {
	ID               uuid.UUID
	BusinessID       uuid.UUID
	ResponsibilityID uuid.UUID
	Tier             string
	State            string
	Version          int64
	CreatedAt        time.Time
	Assignment       Responsibility `gorm:"foreignKey:ResponsibilityID"`
}

func (Customer) TableName() string { return "crm_customers" }

type CustomerLine struct {
	CustomerID uuid.UUID
	LineID     uuid.UUID
	State      string
	ProofType  string
	Evidence   string
	UpdatedAt  time.Time
}

func (CustomerLine) TableName() string { return "crm_customer_lines" }

type SalesMember struct {
	ResponsibilityID uuid.UUID
	UserID           uuid.UUID
	ActorID          uuid.UUID
	RequestID        string
	CreatedAt        time.Time
}

func (SalesMember) TableName() string { return "crm_sales_members" }

type SalesChange struct {
	ResourceType string
	ResourceID   uuid.UUID
	Version      int64
	Action       string
	State        string
	Stage        string
	Note         string
	ActorID      uuid.UUID
	RequestID    string
	CreatedAt    time.Time
	Snapshot     JSONB
}

func (SalesChange) TableName() string { return "crm_sales_changes" }

type Activity struct {
	ID           uuid.UUID
	BusinessID   uuid.UUID
	OrgID        uuid.UUID
	OwnerID      uuid.UUID
	Kind         string
	OccurredAt   time.Time
	Summary      string
	Objection    string
	Participants []uuid.UUID `gorm:"serializer:json"`
	RequestID    string
	CreatedAt    time.Time
}

func (Activity) TableName() string { return "crm_activities" }

type ActivityLink struct {
	ActivityID       uuid.UUID
	ResponsibilityID uuid.UUID
}

func (ActivityLink) TableName() string { return "crm_activity_links" }

type SalesAttachment struct {
	ID         uuid.UUID
	ActivityID uuid.UUID
	Name       string
	Purpose    string
	ExpiresAt  time.Time
	ActorID    uuid.UUID
	RequestID  string
	CreatedAt  time.Time
	Content    []byte
}

func (SalesAttachment) TableName() string { return "crm_sales_attachments" }

type SalesTask struct {
	ID               uuid.UUID
	BusinessID       uuid.UUID
	ResponsibilityID uuid.UUID
	ActivityID       *uuid.UUID
	ContactID        *uuid.UUID
	Purpose          string
	Kind             string
	Title            string
	DueAt            time.Time
	RemindAt         time.Time
	State            string
	Version          int64
	CreatedAt        time.Time
	Assignment       Responsibility `gorm:"foreignKey:ResponsibilityID"`
}

func (SalesTask) TableName() string { return "crm_sales_tasks" }

type ReminderSetting struct {
	UserID        uuid.UUID `gorm:"primaryKey"`
	Frequency     string
	OffsetMinutes int
	QuietStart    int
	QuietEnd      int
	UpdatedAt     time.Time
}

func (ReminderSetting) TableName() string { return "crm_reminder_settings" }

type SalesNotice struct {
	ID        uuid.UUID
	TaskID    uuid.UUID
	UserID    uuid.UUID
	Cycle     string
	CreatedAt time.Time
	ReadAt    *time.Time
}

func (SalesNotice) TableName() string { return "crm_sales_notices" }
