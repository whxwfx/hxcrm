package request

import (
	"time"

	"github.com/google/uuid"
)

type LineInput struct {
	OrgID   uuid.UUID `json:"orgID" binding:"required"`
	Name    string    `json:"name" binding:"required"`
	Sources []string  `json:"sources" binding:"required"`
	Stages  []string  `json:"stages"`
}

type LeadInput struct {
	BusinessID uuid.UUID  `json:"businessID" binding:"required"`
	LineID     uuid.UUID  `json:"lineID" binding:"required"`
	Source     string     `json:"source" binding:"required"`
	BatchID    *uuid.UUID `json:"batchID"`
	RowNo      *int       `json:"rowNo"`
}

type LeadActionInput struct {
	Version    int64  `json:"version" binding:"required"`
	Action     string `json:"action" binding:"required" enums:"claim,assess,defer,resume,invalidate"`
	Note       string `json:"note"`
	ResumeWhen string `json:"resumeWhen"`
}

type AllocateInput struct {
	Version int64      `json:"version" binding:"required"`
	OwnerID *uuid.UUID `json:"ownerID"`
	Note    string     `json:"note" binding:"required"`
}

type OpportunityInput struct {
	BusinessID    uuid.UUID `json:"businessID" binding:"required"`
	LineID        uuid.UUID `json:"lineID" binding:"required"`
	Needs         string    `json:"needs" binding:"required"`
	DecisionChain string    `json:"decisionChain"`
	NextStep      string    `json:"nextStep" binding:"required"`
}

type ConvertInput struct {
	Version       int64  `json:"version" binding:"required"`
	Needs         string `json:"needs" binding:"required"`
	DecisionChain string `json:"decisionChain"`
	NextStep      string `json:"nextStep" binding:"required"`
}

type OpportunityActionInput struct {
	Version       int64      `json:"version" binding:"required"`
	Action        string     `json:"action" binding:"required" enums:"confirm,advance,forecast,pause,resume,lose"`
	Stage         string     `json:"stage" enums:"needs,demo,negotiation,signing"`
	Needs         string     `json:"needs"`
	DecisionChain string     `json:"decisionChain"`
	NextStep      string     `json:"nextStep"`
	AmountCents   *int64     `json:"amountCents"`
	Probability   *int       `json:"probability"`
	ExpectedAt    *time.Time `json:"expectedAt" format:"date-time"`
	ReviewAt      *time.Time `json:"reviewAt" format:"date-time"`
	Note          string     `json:"note"`
}

type WinInput struct {
	Version    int64  `json:"version" binding:"required"`
	Evidence   string `json:"evidence" binding:"required"`
	Conditions string `json:"conditions" binding:"required"`
}

type CustomerInput struct {
	BusinessID uuid.UUID `json:"businessID" binding:"required"`
	LineID     uuid.UUID `json:"lineID" binding:"required"`
	OwnerID    uuid.UUID `json:"ownerID" binding:"required"`
	Tier       string    `json:"tier" binding:"required"`
	ProofType  string    `json:"proofType" binding:"required" enums:"historical,effective,exception"`
	Evidence   string    `json:"evidence" binding:"required"`
}

type CustomerActionInput struct {
	Version   int64      `json:"version" binding:"required"`
	Action    string     `json:"action" binding:"required" enums:"tier,verify,pause,resume,end"`
	LineID    *uuid.UUID `json:"lineID"`
	Tier      string     `json:"tier"`
	ProofType string     `json:"proofType" enums:"historical,effective,exception"`
	Evidence  string     `json:"evidence"`
	Note      string     `json:"note" binding:"required"`
}

type CollaborationInput struct {
	Version int64     `json:"version" binding:"required"`
	UserID  uuid.UUID `json:"userID" binding:"required"`
	Remove  bool      `json:"remove"`
}

type ActivityInput struct {
	BusinessID     uuid.UUID   `json:"businessID" binding:"required"`
	Kind           string      `json:"kind" binding:"required" enums:"meeting,visit,call,message,note"`
	OccurredAt     time.Time   `json:"occurredAt" binding:"required" format:"date-time"`
	Summary        string      `json:"summary" binding:"required"`
	Objection      string      `json:"objection"`
	Participants   []uuid.UUID `json:"participants"`
	OpportunityIDs []uuid.UUID `json:"opportunityIDs"`
	CustomerID     *uuid.UUID  `json:"customerID"`
}

type AttachmentInput struct {
	Name      string    `json:"name" binding:"required"`
	Purpose   string    `json:"purpose" binding:"required"`
	Content   []byte    `json:"content" swaggertype:"string" format:"byte" binding:"required"`
	ExpiresAt time.Time `json:"expiresAt" binding:"required" format:"date-time"`
}

type SalesTaskInput struct {
	BusinessID uuid.UUID  `json:"businessID" binding:"required"`
	ActivityID *uuid.UUID `json:"activityID"`
	ContactID  *uuid.UUID `json:"contactID"`
	Purpose    string     `json:"purpose"`
	Kind       string     `json:"kind" binding:"required" enums:"commitment,visit,todo,contact"`
	Title      string     `json:"title" binding:"required"`
	DueAt      time.Time  `json:"dueAt" binding:"required" format:"date-time"`
	RemindAt   *time.Time `json:"remindAt" format:"date-time"`
}

type TaskActionInput struct {
	Version int64  `json:"version" binding:"required"`
	Action  string `json:"action" binding:"required" enums:"start,complete,cancel"`
	Note    string `json:"note"`
}

type SettingInput struct {
	Frequency     string `json:"frequency" binding:"required" enums:"once,hourly,daily,off"`
	OffsetMinutes int    `json:"offsetMinutes"`
	QuietStart    int    `json:"quietStart"`
	QuietEnd      int    `json:"quietEnd"`
}
