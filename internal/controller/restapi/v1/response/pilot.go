package response

import (
	"time"

	"github.com/google/uuid"
)

type Communication struct {
	ID         uuid.UUID  `json:"id"`
	OrgID      uuid.UUID  `json:"orgID"`
	OwnerID    uuid.UUID  `json:"ownerID"`
	BusinessID uuid.UUID  `json:"businessID"`
	ContactID  uuid.UUID  `json:"contactID"`
	PersonID   uuid.UUID  `json:"personID"`
	Purpose    string     `json:"purpose"`
	Channel    string     `json:"channel"`
	Account    string     `json:"account"`
	ExternalID string     `json:"externalID"`
	Direction  string     `json:"direction"`
	ParentID   *uuid.UUID `json:"parentID"`
	RuleID     *uuid.UUID `json:"ruleID"`
	Body       string     `json:"body"`
	DueAt      time.Time  `json:"dueAt" format:"date-time"`
	CreatedAt  time.Time  `json:"createdAt" format:"date-time"`
	RequestID  string     `json:"requestID"`
	State      string     `json:"state"`
	Version    int64      `json:"version"`
	Attempts   int        `json:"attempts"`
	Result     string     `json:"result"`
	Receipt    string     `json:"receipt"`
	ReviewedBy *uuid.UUID `json:"reviewedBy"`
	UpdatedAt  time.Time  `json:"updatedAt" format:"date-time"`
}

type CallSummary struct {
	TranscriptVersion int64      `json:"transcriptVersion"`
	ID                uuid.UUID  `json:"id"`
	CommunicationID   uuid.UUID  `json:"communicationID"`
	Content           string     `json:"content"`
	Promise           string     `json:"promise"`
	PromisorID        *uuid.UUID `json:"promisorID"`
	DueAt             *time.Time `json:"dueAt" format:"date-time"`
	State             string     `json:"state"`
	Version           int64      `json:"version"`
	ActorID           uuid.UUID  `json:"actorID"`
	RequestID         string     `json:"requestID"`
	CreatedAt         time.Time  `json:"createdAt" format:"date-time"`
	ReviewedBy        *uuid.UUID `json:"reviewedBy"`
	TaskID            *uuid.UUID `json:"taskID"`
}

type AutomationRule struct {
	ID            uuid.UUID  `json:"id"`
	OrgID         uuid.UUID  `json:"orgID"`
	OwnerID       uuid.UUID  `json:"ownerID"`
	BusinessID    uuid.UUID  `json:"businessID"`
	LineID        uuid.UUID  `json:"lineID"`
	Name          string     `json:"name"`
	Trigger       string     `json:"trigger"`
	SourceID      uuid.UUID  `json:"sourceID"`
	OpportunityID *uuid.UUID `json:"opportunityID"`
	Threshold     int64      `json:"threshold"`
	StartsAt      time.Time  `json:"startsAt" format:"date-time"`
	EndsAt        time.Time  `json:"endsAt" format:"date-time"`
	DelayMinutes  int        `json:"delayMinutes"`
	Action        string     `json:"action"`
	Title         string     `json:"title"`
	ContactID     *uuid.UUID `json:"contactID"`
	Purpose       string     `json:"purpose"`
	Channel       string     `json:"channel"`
	Account       string     `json:"account"`
	State         string     `json:"state"`
	Version       int64      `json:"version"`
	PublisherID   *uuid.UUID `json:"publisherID"`
	ExecutorID    *uuid.UUID `json:"executorID"`
	RequestID     string     `json:"requestID"`
	CreatedAt     time.Time  `json:"createdAt" format:"date-time"`
	UpdatedAt     time.Time  `json:"updatedAt" format:"date-time"`
}

type RuleRun struct {
	ID              uuid.UUID  `json:"id"`
	RuleID          uuid.UUID  `json:"ruleID"`
	EventID         uuid.UUID  `json:"eventID"`
	BaseID          *uuid.UUID `json:"baseID"`
	Revision        int64      `json:"revision"`
	Period          string     `json:"period"`
	BusinessID      uuid.UUID  `json:"businessID"`
	Action          string     `json:"action"`
	State           string     `json:"state"`
	TaskID          *uuid.UUID `json:"taskID"`
	CommunicationID *uuid.UUID `json:"communicationID"`
	ActorID         uuid.UUID  `json:"actorID"`
	RequestID       string     `json:"requestID"`
	CreatedAt       time.Time  `json:"createdAt" format:"date-time"`
	Version         int64      `json:"version"`
}

type PilotChange struct {
	ID         uuid.UUID `json:"id"`
	ResourceID uuid.UUID `json:"resourceID"`
	Kind       string    `json:"kind"`
	Version    int64     `json:"version"`
	Action     string    `json:"action"`
	State      string    `json:"state"`
	ActorID    uuid.UUID `json:"actorID"`
	RequestID  string    `json:"requestID"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"createdAt" format:"date-time"`
}

type CallerView struct {
	ContactID  uuid.UUID `json:"contactID"`
	PersonID   uuid.UUID `json:"personID"`
	BusinessID uuid.UUID `json:"businessID"`
	Name       string    `json:"name"`
}

type RuleFactView struct {
	EventID    uuid.UUID  `json:"eventID"`
	BaseID     *uuid.UUID `json:"baseID"`
	Revision   int64      `json:"revision"`
	Period     string     `json:"period"`
	OccurredAt time.Time  `json:"occurredAt" format:"date-time"`
	Value      int64      `json:"value"`
	Previous   int64      `json:"previous"`
	Complete   bool       `json:"complete"`
	Matched    bool       `json:"matched"`
	Reason     string     `json:"reason"`
}

type RecordingView struct {
	CommunicationID uuid.UUID `json:"communicationID"`
	Audio           []byte    `json:"audio"`
	Transcript      string    `json:"transcript"`
	State           string    `json:"state"`
	Version         int64     `json:"version"`
	ExpiresAt       time.Time `json:"expiresAt" format:"date-time"`
}
