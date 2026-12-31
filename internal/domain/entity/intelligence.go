package entity

import (
	"time"

	"github.com/google/uuid"
)

type IntelSource struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	Name       string
	Host       string
	Kind       string
	License    string
	ExpiresAt  *time.Time
	ActorID    uuid.UUID
	RequestID  string
	CreatedAt  time.Time
	DisabledAt *time.Time
	DisabledBy *uuid.UUID
}

func (IntelSource) TableName() string { return "crm_intel_sources" }

type IntelSubscription struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	UserID      uuid.UUID
	LineID      uuid.UUID
	SourceID    *uuid.UUID
	Region      string
	Industry    string
	Keywords    []string `gorm:"serializer:json"`
	RequestID   string
	CreatedAt   time.Time
	CancelledAt *time.Time
}

func (IntelSubscription) TableName() string { return "crm_intel_subscriptions" }

type IntelEvent struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	Issuer     string
	DocumentNo string
	CreatedAt  time.Time
}

func (IntelEvent) TableName() string { return "crm_intel_events" }

type IntelArticle struct {
	ID          uuid.UUID
	EventID     uuid.UUID
	SourceID    uuid.UUID
	ExternalID  string
	Link        string
	Title       string
	Body        string
	Kind        string
	Original    bool
	Revision    int64
	LineID      uuid.UUID
	Region      string
	Keywords    []string `gorm:"serializer:json"`
	PublishedAt time.Time
	EffectiveAt *time.Time
	ActorID     uuid.UUID
	RequestID   string
	CreatedAt   time.Time
}

func (IntelArticle) TableName() string { return "crm_intel_articles" }

type IntelEdition struct {
	ID          uuid.UUID
	EventID     uuid.UUID
	ArticleID   uuid.UUID
	Kind        string
	Revision    int64
	Title       string
	Region      string
	LineID      uuid.UUID
	Keywords    []string `gorm:"serializer:json"`
	PublishedAt time.Time
	EffectiveAt *time.Time
	State       string
	Version     int64
	CreatedAt   time.Time
}

func (IntelEdition) TableName() string { return "crm_intel_editions" }

type IntelDecision struct {
	EditionID uuid.UUID
	Version   int64
	Action    string
	Note      string
	ActorID   uuid.UUID
	RequestID string
	CreatedAt time.Time
}

func (IntelDecision) TableName() string { return "crm_intel_decisions" }

type IntelImpact struct {
	EditionID          uuid.UUID
	OpportunityID      uuid.UUID
	BusinessID         uuid.UUID
	OwnerID            uuid.UUID
	OpportunityVersion int64
	AssignmentVersion  int64
	BusinessVersion    int64
	Name               string
	Region             string
	Reason             string
	Keyword            string
	ReviewAt           *time.Time
}

func (IntelImpact) TableName() string { return "crm_intel_impacts" }

type IntelNotice struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	EventID   uuid.UUID
	EditionID uuid.UUID
	Action    string
	CreatedAt time.Time
	ReadAt    *time.Time
}

func (IntelNotice) TableName() string { return "crm_intel_notices" }
