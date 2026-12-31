package spec

import (
	"time"

	"github.com/google/uuid"
)

type CallerInput struct {
	Value   string
	Purpose string
}

type CommunicationInput struct {
	BusinessID uuid.UUID
	ContactID  uuid.UUID
	Purpose    string
	Channel    string
	Account    string
	ExternalID string
	Body       string
	ParentID   *uuid.UUID
	DueAt      time.Time
}

type PilotDecisionInput struct {
	Version int64
	Action  string
	Note    string
}

type RecordingInput struct {
	Consent string
	Audio   []byte
}

type TranscriptInput struct {
	Version int64
	State   string
	Text    string
}

type SummaryInput struct {
	FromTranscript bool
	Content        string
	Promise        string
	PromisorID     *uuid.UUID
	DueAt          *time.Time
}

type SummaryDecisionInput struct {
	Version int64
	Action  string
	Note    string
	DueAt   *time.Time
}

type RuleInput struct {
	OrgID         uuid.UUID
	BusinessID    uuid.UUID
	LineID        uuid.UUID
	Name          string
	Trigger       string
	SourceID      uuid.UUID
	OpportunityID *uuid.UUID
	Threshold     int64
	StartsAt      time.Time
	EndsAt        time.Time
	DelayMinutes  int
	Action        string
	Title         string
	ContactID     *uuid.UUID
	Purpose       string
	Channel       string
	Account       string
}

type CallerView struct {
	ContactID  uuid.UUID
	PersonID   uuid.UUID
	BusinessID uuid.UUID
	Name       string
}

type RuleFactView struct {
	EventID    uuid.UUID
	BaseID     *uuid.UUID
	Revision   int64
	Period     string
	OccurredAt time.Time
	Value      int64
	Previous   int64
	Complete   bool
	Matched    bool
	Reason     string
}

type RecordingView struct {
	CommunicationID uuid.UUID
	Audio           []byte
	Transcript      string
	State           string
	Version         int64
	ExpiresAt       time.Time
}

type DeliveryInput struct {
	ID          uuid.UUID
	Channel     string
	Account     string
	Destination string
	Body        string
}

type DeliveryView struct {
	State   string
	Receipt string
}

type PilotWork struct {
	Version int64
	ID      uuid.UUID
	ActorID uuid.UUID
	Kind    string
}

type PilotScope struct {
	Dispatch, Review                   *AccessScope
	Access                             AccessScope
	Comm, Intel, Metrics, Follow, Rule *AccessScope
}
type ChannelSettings struct {
	Account       string
	Channels      []string
	RetentionDays int
}
