package request

import (
	"time"

	"github.com/google/uuid"
)

type ProductInput struct {
	OrgID      uuid.UUID `json:"orgID" binding:"required"`
	LineID     uuid.UUID `json:"lineID" binding:"required"`
	Name       string    `json:"name" binding:"required"`
	Unit       string    `json:"unit" binding:"required"`
	Currency   string    `json:"currency" binding:"required"`
	PriceCents int64     `json:"priceCents" binding:"required"`
}

type QuoteItemInput struct {
	ProductID uuid.UUID `json:"productID" binding:"required"`
	Quantity  int64     `json:"quantity" binding:"required"`
	UnitCents int64     `json:"unitCents" binding:"required"`
}

type QuoteInput struct {
	BusinessID    uuid.UUID        `json:"businessID" binding:"required"`
	LineID        uuid.UUID        `json:"lineID" binding:"required"`
	OpportunityID *uuid.UUID       `json:"opportunityID"`
	PreviousID    *uuid.UUID       `json:"previousID"`
	ValidUntil    time.Time        `json:"validUntil" binding:"required" format:"date-time"`
	Note          string           `json:"note" binding:"required"`
	Items         []QuoteItemInput `json:"items" binding:"required"`
}

type PartyInput struct {
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	Role       string    `json:"role" binding:"required"`
}

type ContractInput struct {
	QuoteID     uuid.UUID    `json:"quoteID" binding:"required"`
	PreviousID  *uuid.UUID   `json:"previousID"`
	Kind        string       `json:"kind" binding:"required" enums:"original,revision,amendment,renewal"`
	Number      string       `json:"number" binding:"required"`
	Terms       string       `json:"terms" binding:"required"`
	Outstanding string       `json:"outstanding"`
	StartAt     time.Time    `json:"startAt" binding:"required" format:"date-time"`
	EndAt       time.Time    `json:"endAt" binding:"required" format:"date-time"`
	Parties     []PartyInput `json:"parties" binding:"required"`
	LocationIDs []uuid.UUID  `json:"locationIDs"`
}

type ContractActionInput struct {
	Version     int64   `json:"version" binding:"required"`
	Action      string  `json:"action" binding:"required" enums:"submit,activate,fulfill,expire,terminate,complete"`
	Note        string  `json:"note" binding:"required"`
	Outstanding *string `json:"outstanding"`
}

type ApprovalInput struct {
	Version  int64  `json:"version" binding:"required"`
	Decision string `json:"decision" binding:"required" enums:"approve,reject"`
	Note     string `json:"note" binding:"required"`
}

type SignatureInput struct {
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	Evidence   string    `json:"evidence" binding:"required"`
}

type SignInput struct {
	Version    int64            `json:"version" binding:"required"`
	Signatures []SignatureInput `json:"signatures" binding:"required"`
}

type CooperationInput struct {
	CustomerID  uuid.UUID   `json:"customerID" binding:"required"`
	LineID      uuid.UUID   `json:"lineID" binding:"required"`
	ContractID  *uuid.UUID  `json:"contractID"`
	Scope       string      `json:"scope" binding:"required"`
	Outstanding string      `json:"outstanding"`
	LocationIDs []uuid.UUID `json:"locationIDs"`
}

type OperationActionInput struct {
	Version     int64      `json:"version" binding:"required"`
	Action      string     `json:"action" binding:"required" enums:"install,train,live,pause,resume,complaint,renew,terminate"`
	Note        string     `json:"note" binding:"required"`
	Outstanding *string    `json:"outstanding"`
	LocationID  *uuid.UUID `json:"locationID"`
}

type TeamInput struct {
	AssignmentVersion int64     `json:"assignmentVersion" binding:"required"`
	UserID            uuid.UUID `json:"userID" binding:"required"`
	Remove            bool      `json:"remove"`
}

type SourceAuthInput struct {
	OrgID      uuid.UUID `json:"orgID" binding:"required"`
	LineID     uuid.UUID `json:"lineID" binding:"required"`
	System     string    `json:"system" binding:"required"`
	Metric     string    `json:"metric" binding:"required"`
	Unit       string    `json:"unit" binding:"required"`
	Permission string    `json:"permission" binding:"required"`
	ExpiresAt  time.Time `json:"expiresAt" binding:"required" format:"date-time"`
}

type BindingInput struct {
	ExternalID string    `json:"externalID" binding:"required"`
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	Evidence   string    `json:"evidence" binding:"required"`
}

type MetricInput struct {
	EventID    string    `json:"eventID" binding:"required"`
	ExternalID string    `json:"externalID" binding:"required"`
	Period     string    `json:"period" binding:"required"`
	Revision   int64     `json:"revision" binding:"required"`
	Value      *int64    `json:"value" binding:"required"`
	Complete   *bool     `json:"complete" binding:"required"`
	OccurredAt time.Time `json:"occurredAt" binding:"required" format:"date-time"`
}

type MarketTargetInput struct {
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	Latitude   *float64  `json:"latitude"`
	Longitude  *float64  `json:"longitude"`
}

type MarketInput struct {
	OrgID            uuid.UUID           `json:"orgID" binding:"required"`
	LineID           uuid.UUID           `json:"lineID" binding:"required"`
	BatchID          *uuid.UUID          `json:"batchID"`
	Region           string              `json:"region" binding:"required"`
	Definition       string              `json:"definition" binding:"required"`
	Period           string              `json:"period" binding:"required"`
	SourceID         *uuid.UUID          `json:"sourceID"`
	Baseline         string              `json:"baseline"`
	DenominatorKnown bool                `json:"denominatorKnown"`
	Targets          []MarketTargetInput `json:"targets"`
	BrandIDs         []uuid.UUID         `json:"brandIDs"`
}

type ReconcileInput struct {
	Period   string `json:"period" binding:"required"`
	Expected int64  `json:"expected" binding:"required"`
}
