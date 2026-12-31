package response

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID         uuid.UUID `json:"id"`
	OrgID      uuid.UUID `json:"orgID"`
	LineID     uuid.UUID `json:"lineID"`
	Name       string    `json:"name"`
	Unit       string    `json:"unit"`
	Currency   string    `json:"currency"`
	PriceCents int64     `json:"priceCents"`
	ActorID    uuid.UUID `json:"actorID"`
	RequestID  string    `json:"requestID"`
	CreatedAt  time.Time `json:"createdAt" format:"date-time"`
}

type Quote struct {
	ID            uuid.UUID  `json:"id"`
	OrgID         uuid.UUID  `json:"orgID"`
	OwnerID       uuid.UUID  `json:"ownerID"`
	BusinessID    uuid.UUID  `json:"businessID"`
	LineID        uuid.UUID  `json:"lineID"`
	OpportunityID *uuid.UUID `json:"opportunityID"`
	PreviousID    *uuid.UUID `json:"previousID"`
	Revision      int        `json:"revision"`
	Currency      string     `json:"currency"`
	TotalCents    int64      `json:"totalCents"`
	ValidUntil    time.Time  `json:"validUntil" format:"date-time"`
	Note          string     `json:"note"`
	RequestID     string     `json:"requestID"`
	CreatedAt     time.Time  `json:"createdAt" format:"date-time"`
}

type QuoteItem struct {
	QuoteID     uuid.UUID `json:"quoteID"`
	ProductID   uuid.UUID `json:"productID"`
	ProductName string    `json:"productName"`
	Unit        string    `json:"unit"`
	Quantity    int64     `json:"quantity"`
	UnitCents   int64     `json:"unitCents"`
}

type Contract struct {
	ID                uuid.UUID  `json:"id"`
	OrgID             uuid.UUID  `json:"orgID"`
	BusinessID        uuid.UUID  `json:"businessID"`
	LineID            uuid.UUID  `json:"lineID"`
	ResponsibilityID  uuid.UUID  `json:"responsibilityID"`
	QuoteID           uuid.UUID  `json:"quoteID"`
	PreviousID        *uuid.UUID `json:"previousID"`
	Kind              string     `json:"kind"`
	Number            string     `json:"number"`
	Terms             string     `json:"terms"`
	Currency          string     `json:"currency"`
	TotalCents        int64      `json:"totalCents"`
	StartAt           time.Time  `json:"startAt" format:"date-time"`
	EndAt             time.Time  `json:"endAt" format:"date-time"`
	DrafterID         uuid.UUID  `json:"drafterID"`
	ReviewerID        *uuid.UUID `json:"reviewerID"`
	SignedAt          *time.Time `json:"signedAt" format:"date-time"`
	State             string     `json:"state"`
	Outstanding       string     `json:"outstanding"`
	Version           int64      `json:"version"`
	CreatedAt         time.Time  `json:"createdAt" format:"date-time"`
	OwnerID           *uuid.UUID `json:"ownerID"`
	AssignmentVersion int64      `json:"assignmentVersion"`
	AssignmentStatus  string     `json:"assignmentStatus"`
}

type ContractParty struct {
	ContractID uuid.UUID `json:"contractID"`
	BusinessID uuid.UUID `json:"businessID"`
	Role       string    `json:"role"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	Signature  string    `json:"signature"`
}

type ContractSite struct {
	ContractID  uuid.UUID `json:"contractID"`
	LocationID  uuid.UUID `json:"locationID"`
	OperationID uuid.UUID `json:"operationID"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
}

type Cooperation struct {
	ID                uuid.UUID  `json:"id"`
	OrgID             uuid.UUID  `json:"orgID"`
	BusinessID        uuid.UUID  `json:"businessID"`
	LineID            uuid.UUID  `json:"lineID"`
	CustomerID        uuid.UUID  `json:"customerID"`
	ContractID        *uuid.UUID `json:"contractID"`
	ResponsibilityID  uuid.UUID  `json:"responsibilityID"`
	Basis             string     `json:"basis"`
	Scope             string     `json:"scope"`
	State             string     `json:"state"`
	Outstanding       string     `json:"outstanding"`
	Version           int64      `json:"version"`
	CreatedAt         time.Time  `json:"createdAt" format:"date-time"`
	EndedAt           *time.Time `json:"endedAt" format:"date-time"`
	OwnerID           *uuid.UUID `json:"ownerID"`
	AssignmentVersion int64      `json:"assignmentVersion"`
	AssignmentStatus  string     `json:"assignmentStatus"`
}

type Rollout struct {
	CooperationID uuid.UUID  `json:"cooperationID"`
	LocationID    uuid.UUID  `json:"locationID"`
	OperationID   uuid.UUID  `json:"operationID"`
	InstalledAt   *time.Time `json:"installedAt" format:"date-time"`
	TrainedAt     *time.Time `json:"trainedAt" format:"date-time"`
	LiveAt        *time.Time `json:"liveAt" format:"date-time"`
}

type MetricSource struct {
	LastSyncAt *time.Time `json:"lastSyncAt" format:"date-time"`
	ID         uuid.UUID  `json:"id"`
	OrgID      uuid.UUID  `json:"orgID"`
	LineID     uuid.UUID  `json:"lineID"`
	System     string     `json:"system"`
	Metric     string     `json:"metric"`
	Unit       string     `json:"unit"`
	Permission string     `json:"permission"`
	ExpiresAt  time.Time  `json:"expiresAt" format:"date-time"`
	ActorID    uuid.UUID  `json:"actorID"`
	RequestID  string     `json:"requestID"`
	CreatedAt  time.Time  `json:"createdAt" format:"date-time"`
}

type MetricBinding struct {
	ID         uuid.UUID `json:"id"`
	SourceID   uuid.UUID `json:"sourceID"`
	BusinessID uuid.UUID `json:"businessID"`
	ExternalID string    `json:"externalID"`
	Evidence   string    `json:"evidence"`
	ActorID    uuid.UUID `json:"actorID"`
	RequestID  string    `json:"requestID"`
	CreatedAt  time.Time `json:"createdAt" format:"date-time"`
}

type MetricEvent struct {
	ID         uuid.UUID  `json:"id"`
	SourceID   uuid.UUID  `json:"sourceID"`
	EventID    string     `json:"eventID"`
	ExternalID string     `json:"externalID"`
	BindingID  *uuid.UUID `json:"bindingID"`
	Period     string     `json:"period"`
	Revision   int64      `json:"revision"`
	Value      int64      `json:"value"`
	Complete   bool       `json:"complete"`
	OccurredAt time.Time  `json:"occurredAt" format:"date-time"`
	State      string     `json:"state"`
	ActorID    uuid.UUID  `json:"actorID"`
	RequestID  string     `json:"requestID"`
	CreatedAt  time.Time  `json:"createdAt" format:"date-time"`
	ResolvedBy *uuid.UUID `json:"resolvedBy"`
	ResolvedAt *time.Time `json:"resolvedAt" format:"date-time"`
}

type MarketSnapshot struct {
	ID               uuid.UUID   `json:"id"`
	OrgID            uuid.UUID   `json:"orgID"`
	LineID           uuid.UUID   `json:"lineID"`
	BatchID          *uuid.UUID  `json:"batchID"`
	BrandIDs         []uuid.UUID `json:"brandIDs"`
	Region           string      `json:"region"`
	Definition       string      `json:"definition"`
	Period           string      `json:"period"`
	SourceID         *uuid.UUID  `json:"sourceID"`
	Baseline         string      `json:"baseline"`
	DenominatorKnown bool        `json:"denominatorKnown"`
	ActorID          uuid.UUID   `json:"actorID"`
	RequestID        string      `json:"requestID"`
	CreatedAt        time.Time   `json:"createdAt" format:"date-time"`
}

type MarketRow struct {
	SnapshotID      uuid.UUID  `json:"snapshotID"`
	BusinessID      uuid.UUID  `json:"businessID"`
	Name            string     `json:"name"`
	Latitude        *float64   `json:"latitude"`
	Longitude       *float64   `json:"longitude"`
	Leads           int        `json:"leads"`
	Converted       int        `json:"converted"`
	Opportunities   int        `json:"opportunities"`
	Won             int        `json:"won"`
	Lost            int        `json:"lost"`
	Paused          int        `json:"paused"`
	Signed          bool       `json:"signed"`
	SignedSites     int        `json:"signedSites"`
	Covered         bool       `json:"covered"`
	LiveSites       int        `json:"liveSites"`
	Churned         bool       `json:"churned"`
	CurrentValue    *int64     `json:"currentValue"`
	BaselineValue   *int64     `json:"baselineValue"`
	Comparison      string     `json:"comparison"`
	CurrentEventID  *uuid.UUID `json:"currentEventID"`
	BaselineEventID *uuid.UUID `json:"baselineEventID"`
}

type QuoteView struct {
	Quote Quote       `json:"quote"`
	Items []QuoteItem `json:"items"`
}

type ContractView struct {
	Contract Contract        `json:"contract"`
	Parties  []ContractParty `json:"parties"`
	Sites    []ContractSite  `json:"sites"`
	History  []SalesChange   `json:"history"`
	Quote    QuoteView       `json:"quote"`
}

type CooperationView struct {
	Cooperation Cooperation   `json:"cooperation"`
	Sites       []Rollout     `json:"sites"`
	Members     []uuid.UUID   `json:"members"`
	History     []SalesChange `json:"history"`
	Live        int           `json:"live"`
}

type ReconcileView struct {
	Expected int64      `json:"expected"`
	Received int64      `json:"received"`
	Isolated int64      `json:"isolated"`
	Accepted int64      `json:"accepted"`
	Current  int64      `json:"current"`
	Missing  int64      `json:"missing"`
	Total    int64      `json:"total"`
	LatestAt *time.Time `json:"latestAt" format:"date-time"`
}

type MarketSummaryView struct {
	Sample        int      `json:"sample"`
	Unlocated     int      `json:"unlocated"`
	Signed        int      `json:"signed"`
	SignedSites   int      `json:"signedSites"`
	Covered       int      `json:"covered"`
	LiveSites     int      `json:"liveSites"`
	Churned       int      `json:"churned"`
	Leads         int      `json:"leads"`
	Converted     int      `json:"converted"`
	Opportunities int      `json:"opportunities"`
	Won           int      `json:"won"`
	Lost          int      `json:"lost"`
	Paused        int      `json:"paused"`
	Declined      int      `json:"declined"`
	Missing       int      `json:"missing"`
	ZeroBaseline  int      `json:"zeroBaseline"`
	Coverage      *float64 `json:"coverage"`
	Conversion    *float64 `json:"conversion"`
	WinRate       *float64 `json:"winRate"`
}

type MarketView struct {
	Snapshot MarketSnapshot       `json:"snapshot"`
	Rows     *ListPage[MarketRow] `json:"rows"`
	Summary  MarketSummaryView    `json:"summary"`
}
