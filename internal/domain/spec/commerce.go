package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type ProductInput struct {
	OrgID      uuid.UUID
	LineID     uuid.UUID
	Name       string
	Unit       string
	Currency   string
	PriceCents int64
}

type QuoteItemInput struct {
	ProductID uuid.UUID
	Quantity  int64
	UnitCents int64
}

type QuoteInput struct {
	BusinessID    uuid.UUID
	LineID        uuid.UUID
	OpportunityID *uuid.UUID
	PreviousID    *uuid.UUID
	ValidUntil    time.Time
	Note          string
	Items         []QuoteItemInput
}

type PartyInput struct {
	BusinessID uuid.UUID
	Role       string
}

type ContractInput struct {
	QuoteID     uuid.UUID
	PreviousID  *uuid.UUID
	Kind        string
	Number      string
	Terms       string
	Outstanding string
	StartAt     time.Time
	EndAt       time.Time
	Parties     []PartyInput
	LocationIDs []uuid.UUID
}

type ContractActionInput struct {
	Version     int64
	Action      string
	Note        string
	Outstanding *string
}

type ApprovalInput struct {
	Version  int64
	Decision string
	Note     string
}

type SignatureInput struct {
	BusinessID uuid.UUID
	Evidence   string
}

type SignInput struct {
	Version    int64
	Signatures []SignatureInput
}

type CooperationInput struct {
	CustomerID  uuid.UUID
	LineID      uuid.UUID
	ContractID  *uuid.UUID
	Scope       string
	Outstanding string
	LocationIDs []uuid.UUID
}

type OperationActionInput struct {
	Version     int64
	Action      string
	Note        string
	Outstanding *string
	LocationID  *uuid.UUID
}

type TeamInput struct {
	AssignmentVersion int64
	UserID            uuid.UUID
	Remove            bool
}

type SourceAuthInput struct {
	OrgID      uuid.UUID
	LineID     uuid.UUID
	System     string
	Metric     string
	Unit       string
	Permission string
	ExpiresAt  time.Time
}

type BindingInput struct {
	ExternalID string
	BusinessID uuid.UUID
	Evidence   string
}

type MetricInput struct {
	EventID    string
	ExternalID string
	Period     string
	Revision   int64
	Value      *int64
	Complete   *bool
	OccurredAt time.Time
}

type MarketTargetInput struct {
	BusinessID uuid.UUID
	Latitude   *float64
	Longitude  *float64
}

type MarketInput struct {
	BatchID          *uuid.UUID
	OrgID            uuid.UUID
	LineID           uuid.UUID
	Region           string
	Definition       string
	Period           string
	SourceID         *uuid.UUID
	Baseline         string
	DenominatorKnown bool
	Targets          []MarketTargetInput
	BrandIDs         []uuid.UUID
}

type ReconcileInput struct {
	Period   string
	Expected int64
}

// CommerceQuery 为业务、状态、月份和外部标识的可选过滤条件。
type CommerceQuery struct {
	PageQuery
	BusinessID, LineID        *uuid.UUID
	State, Period, ExternalID string
}

type QuoteView struct {
	Quote entity.Quote
	Items []entity.QuoteItem
}

type ContractView struct {
	Contract entity.Contract
	Parties  []entity.ContractParty
	Sites    []entity.ContractSite
	History  []entity.SalesChange
	Quote    QuoteView
}

type CooperationView struct {
	Cooperation entity.Cooperation
	Sites       []entity.Rollout
	Members     []uuid.UUID
	History     []entity.SalesChange
	Live        int
}

type ReconcileView struct {
	Expected, Received, Isolated, Accepted, Current, Missing int64
	Total                                                    int64
	LatestAt                                                 *time.Time
}

type MarketView struct {
	Snapshot entity.MarketSnapshot
	Rows     *Result[entity.MarketRow]
	Summary  MarketSummaryView
}

type MarketSummaryView struct {
	Sample, Unlocated                                  int
	Signed, SignedSites, Covered, LiveSites, Churned   int
	Leads, Converted, Opportunities, Won, Lost, Paused int
	Declined, Missing, ZeroBaseline                    int
	Coverage, Conversion, WinRate                      *float64
}

type MarketDataView struct {
	Targets       []entity.Business
	Leads         []entity.SalesLead
	Opportunities []entity.Opportunity
	Outcomes      []entity.SalesChange
	Contracts     []entity.Contract
	SignedSites   []entity.ContractSite
	Cooperations  []entity.Cooperation
	Rollouts      []entity.Rollout
	Bindings      []entity.MetricBinding
	Events        []entity.MetricEvent
}
