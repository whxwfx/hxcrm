package request

import (
	"time"

	"github.com/google/uuid"
)

type CallerInput struct {
	Value   string `json:"value" binding:"required"`
	Purpose string `json:"purpose" binding:"required"`
}

type CommunicationInput struct {
	BusinessID uuid.UUID  `json:"businessID" binding:"required"`
	ContactID  uuid.UUID  `json:"contactID" binding:"required"`
	Purpose    string     `json:"purpose" binding:"required"`
	Channel    string     `json:"channel" binding:"required"`
	Account    string     `json:"account" binding:"required"`
	ExternalID string     `json:"externalID" binding:"required"`
	Body       string     `json:"body"`
	ParentID   *uuid.UUID `json:"parentID"`
	DueAt      time.Time  `json:"dueAt" binding:"required" format:"date-time"`
}

type PilotDecisionInput struct {
	Version int64  `json:"version" binding:"required"`
	Action  string `json:"action" binding:"required"`
	Note    string `json:"note" binding:"required"`
}

type RecordingInput struct {
	Consent string `json:"consent" binding:"required"`
	Audio   []byte `json:"audio" binding:"required"`
}

type TranscriptInput struct {
	Version int64  `json:"version" binding:"required"`
	State   string `json:"state" binding:"required"`
	Text    string `json:"text"`
}

type SummaryInput struct {
	FromTranscript bool       `json:"fromTranscript"`
	Content        string     `json:"content" binding:"required"`
	Promise        string     `json:"promise"`
	PromisorID     *uuid.UUID `json:"promisorID"`
	DueAt          *time.Time `json:"dueAt" format:"date-time"`
}

type SummaryDecisionInput struct {
	Version int64      `json:"version" binding:"required"`
	Action  string     `json:"action" binding:"required"`
	Note    string     `json:"note" binding:"required"`
	DueAt   *time.Time `json:"dueAt" format:"date-time"`
}

type RuleInput struct {
	OrgID         uuid.UUID  `json:"orgID" binding:"required"`
	BusinessID    uuid.UUID  `json:"businessID" binding:"required"`
	LineID        uuid.UUID  `json:"lineID" binding:"required"`
	Name          string     `json:"name" binding:"required"`
	Trigger       string     `json:"trigger" binding:"required"`
	SourceID      uuid.UUID  `json:"sourceID" binding:"required"`
	OpportunityID *uuid.UUID `json:"opportunityID"`
	Threshold     int64      `json:"threshold"`
	StartsAt      time.Time  `json:"startsAt" binding:"required" format:"date-time"`
	EndsAt        time.Time  `json:"endsAt" binding:"required" format:"date-time"`
	DelayMinutes  int        `json:"delayMinutes"`
	Action        string     `json:"action" binding:"required"`
	Title         string     `json:"title" binding:"required"`
	ContactID     *uuid.UUID `json:"contactID"`
	Purpose       string     `json:"purpose"`
	Channel       string     `json:"channel"`
	Account       string     `json:"account"`
}
