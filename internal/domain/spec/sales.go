package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type LineInput struct {
	OrgID   uuid.UUID
	Name    string
	Sources []string
	Stages  []string
}

type LeadInput struct {
	BusinessID uuid.UUID
	LineID     uuid.UUID
	Source     string
	BatchID    *uuid.UUID
	RowNo      *int
}

type LeadActionInput struct {
	Version    int64
	Action     string
	Note       string
	ResumeWhen string
}

type AllocateInput struct {
	Version int64
	OwnerID *uuid.UUID
	Note    string
}

type OpportunityInput struct {
	BusinessID    uuid.UUID
	LineID        uuid.UUID
	Needs         string
	DecisionChain string
	NextStep      string
}

type ConvertInput struct {
	Version       int64
	Needs         string
	DecisionChain string
	NextStep      string
}

type OpportunityActionInput struct {
	Version       int64
	Action        string
	Stage         string
	Needs         string
	DecisionChain string
	NextStep      string
	AmountCents   *int64
	Probability   *int
	ExpectedAt    *time.Time
	ReviewAt      *time.Time
	Note          string
}

type WinInput struct {
	Version    int64
	Evidence   string
	Conditions string
}

type CustomerInput struct {
	BusinessID uuid.UUID
	LineID     uuid.UUID
	OwnerID    uuid.UUID
	Tier       string
	ProofType  string
	Evidence   string
}

type CustomerActionInput struct {
	Version   int64
	Action    string
	LineID    *uuid.UUID
	Tier      string
	ProofType string
	Evidence  string
	Note      string
}

type CollaborationInput struct {
	Version int64
	UserID  uuid.UUID
	Remove  bool
}

type ActivityInput struct {
	BusinessID     uuid.UUID
	Kind           string
	OccurredAt     time.Time
	Summary        string
	Objection      string
	Participants   []uuid.UUID
	OpportunityIDs []uuid.UUID
	CustomerID     *uuid.UUID
}

type AttachmentInput struct {
	Name      string
	Purpose   string
	Content   []byte
	ExpiresAt time.Time
}

type SalesTaskInput struct {
	BusinessID uuid.UUID
	ActivityID *uuid.UUID
	ContactID  *uuid.UUID
	Purpose    string
	Kind       string
	Title      string
	DueAt      time.Time
	RemindAt   *time.Time
}

type TaskActionInput struct {
	Version int64
	Action  string
	Note    string
}

type SettingInput struct {
	Frequency     string
	OffsetMinutes int
	QuietStart    int
	QuietEnd      int
}

type SalesQuery struct {
	PageQuery
	BusinessID, LineID, OpportunityID, CustomerID, ActivityID, OwnerID *uuid.UUID
	State, Stage, Kind                                                 string
	From, Until                                                        *time.Time
	Personal, Overdue                                                  bool
}
type LeadView struct {
	Lead          entity.SalesLead
	OpportunityID *uuid.UUID
	History       []entity.SalesChange
}
type OpportunityView struct {
	Opportunity entity.Opportunity
	Members     []uuid.UUID
	History     []entity.SalesChange
}
type CustomerView struct {
	Customer entity.Customer
	Lines    []entity.CustomerLine
	Members  []uuid.UUID
	History  []entity.SalesChange
}
type ActivityView struct {
	Activity       entity.Activity
	OpportunityIDs []uuid.UUID
	CustomerID     *uuid.UUID
	Attachments    []entity.SalesAttachment
	Partial        bool
}
type SalesTaskView struct {
	Task    entity.SalesTask
	History []entity.SalesChange
}
type WorkbenchView struct {
	Tasks                        *Result[entity.SalesTask]
	Overdue, Today, Open, Unread int64
}
