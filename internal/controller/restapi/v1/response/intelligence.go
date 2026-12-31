package response

import (
	"time"

	"github.com/google/uuid"
)

type IntelSource struct {
	ID         uuid.UUID  `json:"id"`
	OrgID      uuid.UUID  `json:"orgID"`
	Name       string     `json:"name"`
	Host       string     `json:"host"`
	Kind       string     `json:"kind"`
	License    string     `json:"license"`
	ExpiresAt  *time.Time `json:"expiresAt" format:"date-time"`
	ActorID    uuid.UUID  `json:"actorID"`
	RequestID  string     `json:"requestID"`
	CreatedAt  time.Time  `json:"createdAt" format:"date-time"`
	DisabledAt *time.Time `json:"disabledAt" format:"date-time"`
	DisabledBy *uuid.UUID `json:"disabledBy"`
}

type IntelSubscription struct {
	ID          uuid.UUID  `json:"id"`
	OrgID       uuid.UUID  `json:"orgID"`
	UserID      uuid.UUID  `json:"userID"`
	LineID      uuid.UUID  `json:"lineID"`
	SourceID    *uuid.UUID `json:"sourceID"`
	Region      string     `json:"region"`
	Industry    string     `json:"industry"`
	Keywords    []string   `json:"keywords"`
	RequestID   string     `json:"requestID"`
	CreatedAt   time.Time  `json:"createdAt" format:"date-time"`
	CancelledAt *time.Time `json:"cancelledAt" format:"date-time"`
}

type IntelEvent struct {
	ID         uuid.UUID `json:"id"`
	OrgID      uuid.UUID `json:"orgID"`
	Issuer     string    `json:"issuer"`
	DocumentNo string    `json:"documentNo"`
	CreatedAt  time.Time `json:"createdAt" format:"date-time"`
}

type IntelArticle struct {
	ID          uuid.UUID  `json:"id"`
	EventID     uuid.UUID  `json:"eventID"`
	SourceID    uuid.UUID  `json:"sourceID"`
	ExternalID  string     `json:"externalID"`
	Link        string     `json:"link"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Kind        string     `json:"kind"`
	Original    bool       `json:"original"`
	Revision    int64      `json:"revision"`
	LineID      uuid.UUID  `json:"lineID"`
	Region      string     `json:"region"`
	Keywords    []string   `json:"keywords"`
	PublishedAt time.Time  `json:"publishedAt" format:"date-time"`
	EffectiveAt *time.Time `json:"effectiveAt" format:"date-time"`
	ActorID     uuid.UUID  `json:"actorID"`
	RequestID   string     `json:"requestID"`
	CreatedAt   time.Time  `json:"createdAt" format:"date-time"`
}

type IntelEdition struct {
	ID          uuid.UUID  `json:"id"`
	EventID     uuid.UUID  `json:"eventID"`
	ArticleID   uuid.UUID  `json:"articleID"`
	Kind        string     `json:"kind"`
	Revision    int64      `json:"revision"`
	Title       string     `json:"title"`
	Region      string     `json:"region"`
	LineID      uuid.UUID  `json:"lineID"`
	Keywords    []string   `json:"keywords"`
	PublishedAt time.Time  `json:"publishedAt" format:"date-time"`
	EffectiveAt *time.Time `json:"effectiveAt" format:"date-time"`
	State       string     `json:"state"`
	Version     int64      `json:"version"`
	CreatedAt   time.Time  `json:"createdAt" format:"date-time"`
}

type IntelDecision struct {
	EditionID uuid.UUID `json:"editionID"`
	Version   int64     `json:"version"`
	Action    string    `json:"action"`
	Note      string    `json:"note"`
	ActorID   uuid.UUID `json:"actorID"`
	RequestID string    `json:"requestID"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
}

type IntelImpact struct {
	EditionID          uuid.UUID  `json:"editionID"`
	OpportunityID      uuid.UUID  `json:"opportunityID"`
	BusinessID         uuid.UUID  `json:"businessID"`
	OwnerID            uuid.UUID  `json:"ownerID"`
	OpportunityVersion int64      `json:"opportunityVersion"`
	AssignmentVersion  int64      `json:"assignmentVersion"`
	BusinessVersion    int64      `json:"businessVersion"`
	Name               string     `json:"name"`
	Region             string     `json:"region"`
	Reason             string     `json:"reason"`
	Keyword            string     `json:"keyword"`
	ReviewAt           *time.Time `json:"reviewAt" format:"date-time"`
}

type IntelNotice struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"userID"`
	EventID   uuid.UUID  `json:"eventID"`
	EditionID uuid.UUID  `json:"editionID"`
	Action    string     `json:"action"`
	CreatedAt time.Time  `json:"createdAt" format:"date-time"`
	ReadAt    *time.Time `json:"readAt" format:"date-time"`
}

type IntelEventView struct {
	Event     IntelEvent      `json:"event"`
	Editions  []IntelEdition  `json:"editions"`
	CurrentID *uuid.UUID      `json:"currentID"`
	Decisions []IntelDecision `json:"decisions"`
}

type IntelReceiptView struct {
	EventID   uuid.UUID  `json:"eventID"`
	ArticleID uuid.UUID  `json:"articleID"`
	EditionID *uuid.UUID `json:"editionID"`
}
