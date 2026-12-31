package entity

import (
	"time"

	"github.com/google/uuid"
)

type Communication struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	OwnerID    uuid.UUID
	BusinessID uuid.UUID
	ContactID  uuid.UUID
	PersonID   uuid.UUID
	Purpose    string
	Channel    string
	Account    string
	ExternalID string
	Direction  string
	ParentID   *uuid.UUID
	RuleID     *uuid.UUID
	Body       string
	DueAt      time.Time
	CreatedAt  time.Time
	RequestID  string
	State      string
	Version    int64
	Attempts   int
	Result     string
	Receipt    string
	ReviewedBy *uuid.UUID
	UpdatedAt  time.Time
}

func (Communication) TableName() string { return "crm_communications" }

type CallRecording struct {
	CommunicationID uuid.UUID `gorm:"primaryKey"`
	Consent         string
	Audio           []byte
	Transcript      string
	State           string
	Version         int64
	ExpiresAt       time.Time
	CreatedAt       time.Time
	ActorID         uuid.UUID
	RequestID       string
}

func (CallRecording) TableName() string { return "crm_call_recordings" }

type CallSummary struct {
	TranscriptVersion int64
	ID                uuid.UUID
	CommunicationID   uuid.UUID
	Content           string
	Promise           string
	PromisorID        *uuid.UUID
	DueAt             *time.Time
	State             string
	Version           int64
	ActorID           uuid.UUID
	RequestID         string
	CreatedAt         time.Time
	ReviewedBy        *uuid.UUID
	TaskID            *uuid.UUID
}

func (CallSummary) TableName() string { return "crm_call_summaries" }

type AutomationRule struct {
	ID            uuid.UUID
	OrgID         uuid.UUID
	OwnerID       uuid.UUID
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
	State         string
	Version       int64
	PublisherID   *uuid.UUID
	ExecutorID    *uuid.UUID
	RequestID     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (AutomationRule) TableName() string { return "crm_automation_rules" }

type RuleRun struct {
	ID              uuid.UUID
	RuleID          uuid.UUID
	EventID         uuid.UUID
	BaseID          *uuid.UUID
	Revision        int64
	Period          string
	BusinessID      uuid.UUID
	Action          string
	State           string
	TaskID          *uuid.UUID
	CommunicationID *uuid.UUID
	ActorID         uuid.UUID
	RequestID       string
	CreatedAt       time.Time
	Version         int64
}

func (RuleRun) TableName() string { return "crm_rule_runs" }

type PilotChange struct {
	ID         uuid.UUID
	ResourceID uuid.UUID
	Kind       string
	Version    int64
	Action     string
	State      string
	ActorID    uuid.UUID
	RequestID  string
	Note       string
	CreatedAt  time.Time
}

func (PilotChange) TableName() string { return "crm_pilot_changes" }
