package entity

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	LineID     uuid.UUID
	Name       string
	Unit       string
	Currency   string
	PriceCents int64
	ActorID    uuid.UUID
	RequestID  string
	CreatedAt  time.Time
}

func (Product) TableName() string { return "crm_products" }

type Quote struct {
	ID            uuid.UUID
	OrgID         uuid.UUID
	OwnerID       uuid.UUID
	BusinessID    uuid.UUID
	LineID        uuid.UUID
	OpportunityID *uuid.UUID
	PreviousID    *uuid.UUID
	Revision      int
	Currency      string
	TotalCents    int64
	ValidUntil    time.Time
	Note          string
	RequestID     string
	CreatedAt     time.Time
}

func (Quote) TableName() string { return "crm_quotes" }

type QuoteItem struct {
	QuoteID     uuid.UUID
	ProductID   uuid.UUID
	ProductName string
	Unit        string
	Quantity    int64
	UnitCents   int64
}

func (QuoteItem) TableName() string { return "crm_quote_items" }

type Contract struct {
	ID               uuid.UUID
	OrgID            uuid.UUID
	BusinessID       uuid.UUID
	LineID           uuid.UUID
	ResponsibilityID uuid.UUID
	QuoteID          uuid.UUID
	PreviousID       *uuid.UUID
	Kind             string
	Number           string
	Terms            string
	Currency         string
	TotalCents       int64
	StartAt          time.Time
	EndAt            time.Time
	DrafterID        uuid.UUID
	ReviewerID       *uuid.UUID
	SignedAt         *time.Time
	State            string
	Outstanding      string
	Version          int64
	CreatedAt        time.Time
	Assignment       Responsibility `gorm:"foreignKey:ResponsibilityID"`
}

func (Contract) TableName() string { return "crm_contracts" }

type ContractParty struct {
	ContractID uuid.UUID
	BusinessID uuid.UUID
	Role       string
	Name       string
	Code       string
	Signature  string
}

func (ContractParty) TableName() string { return "crm_contract_parties" }

type ContractSite struct {
	ContractID  uuid.UUID
	LocationID  uuid.UUID
	OperationID uuid.UUID
	Name        string
	Address     string
}

func (ContractSite) TableName() string { return "crm_contract_sites" }

type Cooperation struct {
	ID               uuid.UUID
	OrgID            uuid.UUID
	BusinessID       uuid.UUID
	LineID           uuid.UUID
	CustomerID       uuid.UUID
	ContractID       *uuid.UUID
	ResponsibilityID uuid.UUID
	Basis            string
	Scope            string
	State            string
	Outstanding      string
	Version          int64
	CreatedAt        time.Time
	EndedAt          *time.Time
	Assignment       Responsibility `gorm:"foreignKey:ResponsibilityID"`
}

func (Cooperation) TableName() string { return "crm_cooperations" }

type Rollout struct {
	CooperationID uuid.UUID
	LocationID    uuid.UUID
	OperationID   uuid.UUID
	InstalledAt   *time.Time
	TrainedAt     *time.Time
	LiveAt        *time.Time
}

func (Rollout) TableName() string { return "crm_rollouts" }

type MetricSource struct {
	LastSyncAt *time.Time
	ID         uuid.UUID
	OrgID      uuid.UUID
	LineID     uuid.UUID
	System     string
	Metric     string
	Unit       string
	Permission string
	ExpiresAt  time.Time
	ActorID    uuid.UUID
	RequestID  string
	CreatedAt  time.Time
}

func (MetricSource) TableName() string { return "crm_metric_sources" }

type MetricBinding struct {
	ID         uuid.UUID
	SourceID   uuid.UUID
	BusinessID uuid.UUID
	ExternalID string
	Evidence   string
	ActorID    uuid.UUID
	RequestID  string
	CreatedAt  time.Time
}

func (MetricBinding) TableName() string { return "crm_metric_bindings" }

type MetricEvent struct {
	ID         uuid.UUID
	SourceID   uuid.UUID
	EventID    string
	ExternalID string
	BindingID  *uuid.UUID
	Period     string
	Revision   int64
	Value      int64
	Complete   bool
	OccurredAt time.Time
	State      string
	ActorID    uuid.UUID
	RequestID  string
	CreatedAt  time.Time
	ResolvedBy *uuid.UUID
	ResolvedAt *time.Time
}

func (MetricEvent) TableName() string { return "crm_metric_events" }

type MarketSnapshot struct {
	BatchID          *uuid.UUID
	BrandIDs         []uuid.UUID `gorm:"serializer:json"`
	ID               uuid.UUID
	OrgID            uuid.UUID
	LineID           uuid.UUID
	Region           string
	Definition       string
	Period           string
	SourceID         *uuid.UUID
	Baseline         string
	DenominatorKnown bool
	ActorID          uuid.UUID
	RequestID        string
	CreatedAt        time.Time
}

func (MarketSnapshot) TableName() string { return "crm_market_snapshots" }

type MarketRow struct {
	CurrentEventID  *uuid.UUID
	BaselineEventID *uuid.UUID
	SnapshotID      uuid.UUID
	BusinessID      uuid.UUID
	Name            string
	Latitude        *float64
	Longitude       *float64
	Leads           int
	Converted       int
	Opportunities   int
	Won             int
	Lost            int
	Paused          int
	Signed          bool
	SignedSites     int
	Covered         bool
	LiveSites       int
	Churned         bool
	CurrentValue    *int64
	BaselineValue   *int64
	Comparison      string
}

func (MarketRow) TableName() string { return "crm_market_rows" }
