package response

import (
	"time"

	"github.com/google/uuid"
)

type ResourceID struct {
	ID uuid.UUID `json:"id"`
}

type Business struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"orgID"`
	OwnerID   uuid.UUID `json:"ownerID"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Code      string    `json:"code"`
	Address   string    `json:"address"`
	Phone     string    `json:"phone"`
	Status    string    `json:"status"`
	Version   int64     `json:"version"`
}

type BusinessRevision struct {
	Version   int64      `json:"version"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	Phone     string     `json:"phone"`
	Status    string     `json:"status"`
	Evidence  string     `json:"evidence"`
	ActorID   uuid.UUID  `json:"actorID"`
	RequestID string     `json:"requestID"`
	BatchID   *uuid.UUID `json:"batchID"`
	RowNo     *int       `json:"rowNo"`
	CreatedAt time.Time  `json:"createdAt"`
}

type Qualification struct {
	ID         uuid.UUID `json:"id"`
	Kind       string    `json:"kind"`
	Number     string    `json:"number"`
	Evidence   string    `json:"evidence"`
	ValidFrom  string    `json:"validFrom"`
	ValidUntil *string   `json:"validUntil"`
	ActorID    uuid.UUID `json:"actorID"`
}

type Location struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"orgID"`
	OwnerID   uuid.UUID `json:"ownerID"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Address   string    `json:"address"`
}

type Operation struct {
	ID         uuid.UUID  `json:"id"`
	BusinessID uuid.UUID  `json:"businessID"`
	StartDate  string     `json:"startDate"`
	EndDate    *string    `json:"endDate"`
	Evidence   string     `json:"evidence"`
	ActorID    uuid.UUID  `json:"actorID"`
	EndedBy    *uuid.UUID `json:"endedBy"`
	LocationID uuid.UUID  `json:"locationID"`
}

type Person struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"orgID"`
	OwnerID   uuid.UUID `json:"ownerID"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Source    string    `json:"source"`
}

type Affiliation struct {
	ID         uuid.UUID  `json:"id"`
	BusinessID uuid.UUID  `json:"businessID"`
	StartDate  string     `json:"startDate"`
	EndDate    *string    `json:"endDate"`
	Evidence   string     `json:"evidence"`
	ActorID    uuid.UUID  `json:"actorID"`
	EndedBy    *uuid.UUID `json:"endedBy"`
	PersonID   uuid.UUID  `json:"personID"`
	Department string     `json:"department"`
	Title      string     `json:"title"`
}

type DecisionRole struct {
	ID            uuid.UUID `json:"id"`
	AffiliationID uuid.UUID `json:"affiliationID"`
	BusinessLine  string    `json:"businessLine"`
	Role          string    `json:"role"`
	Evidence      string    `json:"evidence"`
	ActorID       uuid.UUID `json:"actorID"`
}

type Contact struct {
	ID        uuid.UUID `json:"id"`
	Channel   string    `json:"channel"`
	Value     string    `json:"value"`
	Source    string    `json:"source"`
	Purpose   string    `json:"purpose"`
	Preferred bool      `json:"preferred"`
	Refused   bool      `json:"refused"`
	ExpiresAt time.Time `json:"expiresAt"`
	Version   int64     `json:"version"`
}

type ImportSource struct {
	ID         uuid.UUID         `json:"id"`
	OrgID      uuid.UUID         `json:"orgID"`
	OwnerID    uuid.UUID         `json:"ownerID"`
	Name       string            `json:"name"`
	CreatedAt  time.Time         `json:"createdAt"`
	Permission string            `json:"permission"`
	Purpose    string            `json:"purpose"`
	Mapping    map[string]string `json:"mapping"`
	ExpiresAt  time.Time         `json:"expiresAt"`
}

type ImportBatch struct {
	ID           uuid.UUID  `json:"id"`
	OrgID        uuid.UUID  `json:"orgID"`
	OwnerID      uuid.UUID  `json:"ownerID"`
	SourceID     uuid.UUID  `json:"sourceID"`
	Fingerprint  string     `json:"fingerprint"`
	CollectedAt  time.Time  `json:"collectedAt"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	State        string     `json:"state"`
	Total        int        `json:"total"`
	Processed    int        `json:"processed"`
	Message      string     `json:"message"`
	RequestID    string     `json:"requestID"`
	RolledBackBy *uuid.UUID `json:"rolledBackBy"`
}

type ImportRow struct {
	RowNo           int               `json:"rowNo"`
	Raw             map[string]string `json:"raw"`
	Fingerprint     string            `json:"fingerprint"`
	Plan            string            `json:"plan"`
	Result          string            `json:"result"`
	Reason          string            `json:"reason"`
	BusinessID      *uuid.UUID        `json:"businessID"`
	ExpectedVersion int64             `json:"expectedVersion"`
	WrittenVersion  int64             `json:"writtenVersion"`
	Decision        string            `json:"decision"`
	ReviewedBy      *uuid.UUID        `json:"reviewedBy"`
	ReviewNote      string            `json:"reviewNote"`
	ReviewedAt      *time.Time        `json:"reviewedAt"`
	Rollback        string            `json:"rollback"`
}

type RollbackView struct {
	LaterChanges   int64 `json:"laterChanges"`
	Qualifications int64 `json:"qualifications"`
	Operations     int64 `json:"operations"`
	Affiliations   int64 `json:"affiliations"`

	Affected int64 `json:"affected"`
	Blocked  int64 `json:"blocked"`
}

type BusinessView struct {
	Business       Business           `json:"business"`
	Revisions      []BusinessRevision `json:"revisions"`
	Qualifications []Qualification    `json:"qualifications"`
	Operations     []Operation        `json:"operations"`
	Affiliations   []Affiliation      `json:"affiliations"`
	Roles          []DecisionRole     `json:"roles"`
}

type LocationView struct {
	Location   Location    `json:"location"`
	Operations []Operation `json:"operations"`
}

type PersonView struct {
	Person       Person         `json:"person"`
	Affiliations []Affiliation  `json:"affiliations"`
	Roles        []DecisionRole `json:"roles"`
}

type ImportView struct {
	Batch  ImportBatch      `json:"batch"`
	Counts map[string]int64 `json:"counts"`
	Repeat bool             `json:"repeat"`
}
