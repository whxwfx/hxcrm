package response

import (
	"time"

	"github.com/google/uuid"
)

type SalesLine struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"orgID"`
	Name      string    `json:"name"`
	Sources   []string  `json:"sources"`
	Stages    []string  `json:"stages"`
	ActorID   uuid.UUID `json:"actorID"`
	RequestID string    `json:"requestID"`
	CreatedAt time.Time `json:"createdAt"`
}

type SalesLead struct {
	ID         uuid.UUID  `json:"id"`
	BusinessID uuid.UUID  `json:"businessID"`
	LineID     uuid.UUID  `json:"lineID"`
	OrgID      uuid.UUID  `json:"orgID"`
	OwnerID    *uuid.UUID `json:"ownerID"`
	Source     string     `json:"source"`
	BatchID    *uuid.UUID `json:"batchID"`
	RowNo      *int       `json:"rowNo"`
	State      string     `json:"state"`
	Round      int        `json:"round"`
	Assessment string     `json:"assessment"`
	ResumeWhen string     `json:"resumeWhen"`
	Version    int64      `json:"version"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type Opportunity struct {
	ID                uuid.UUID  `json:"id"`
	BusinessID        uuid.UUID  `json:"businessID"`
	LineID            uuid.UUID  `json:"lineID"`
	ResponsibilityID  uuid.UUID  `json:"responsibilityID"`
	LeadID            *uuid.UUID `json:"leadID"`
	PreviousID        *uuid.UUID `json:"previousID"`
	Needs             string     `json:"needs"`
	DecisionChain     string     `json:"decisionChain"`
	Stage             string     `json:"stage"`
	State             string     `json:"state"`
	NextStep          string     `json:"nextStep"`
	AmountCents       int64      `json:"amountCents"`
	Probability       int        `json:"probability"`
	ExpectedAt        *time.Time `json:"expectedAt"`
	ReviewAt          *time.Time `json:"reviewAt"`
	Reason            string     `json:"reason"`
	Evidence          string     `json:"evidence"`
	Version           int64      `json:"version"`
	CreatedAt         time.Time  `json:"createdAt"`
	OwnerID           *uuid.UUID `json:"ownerID"`
	OrgID             uuid.UUID  `json:"orgID"`
	AssignmentStatus  string     `json:"assignmentStatus"`
	AssignmentVersion int64      `json:"assignmentVersion"`
}

type Customer struct {
	ID                uuid.UUID  `json:"id"`
	BusinessID        uuid.UUID  `json:"businessID"`
	ResponsibilityID  uuid.UUID  `json:"responsibilityID"`
	Tier              string     `json:"tier"`
	State             string     `json:"state"`
	Version           int64      `json:"version"`
	CreatedAt         time.Time  `json:"createdAt"`
	OwnerID           *uuid.UUID `json:"ownerID"`
	OrgID             uuid.UUID  `json:"orgID"`
	AssignmentStatus  string     `json:"assignmentStatus"`
	AssignmentVersion int64      `json:"assignmentVersion"`
}

type CustomerLine struct {
	CustomerID uuid.UUID `json:"customerID"`
	LineID     uuid.UUID `json:"lineID"`
	State      string    `json:"state"`
	ProofType  string    `json:"proofType"`
	Evidence   string    `json:"evidence"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type SalesChange struct {
	ResourceType string    `json:"resourceType"`
	ResourceID   uuid.UUID `json:"resourceID"`
	Version      int64     `json:"version"`
	Action       string    `json:"action"`
	State        string    `json:"state"`
	Stage        string    `json:"stage"`
	Note         string    `json:"note"`
	ActorID      uuid.UUID `json:"actorID"`
	RequestID    string    `json:"requestID"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Activity struct {
	ID           uuid.UUID   `json:"id"`
	BusinessID   uuid.UUID   `json:"businessID"`
	OrgID        uuid.UUID   `json:"orgID"`
	AuthorID     uuid.UUID   `json:"authorID"`
	Kind         string      `json:"kind"`
	OccurredAt   time.Time   `json:"occurredAt"`
	Summary      string      `json:"summary"`
	Objection    string      `json:"objection"`
	Participants []uuid.UUID `json:"participants"`
	RequestID    string      `json:"requestID"`
	CreatedAt    time.Time   `json:"createdAt"`
}

type SalesAttachment struct {
	ID         uuid.UUID `json:"id"`
	ActivityID uuid.UUID `json:"activityID"`
	Name       string    `json:"name"`
	Purpose    string    `json:"purpose"`
	ExpiresAt  time.Time `json:"expiresAt"`
	ActorID    uuid.UUID `json:"actorID"`
	RequestID  string    `json:"requestID"`
	CreatedAt  time.Time `json:"createdAt"`
}

type SalesTask struct {
	ID                uuid.UUID  `json:"id"`
	BusinessID        uuid.UUID  `json:"businessID"`
	ResponsibilityID  uuid.UUID  `json:"responsibilityID"`
	ActivityID        *uuid.UUID `json:"activityID"`
	ContactID         *uuid.UUID `json:"contactID"`
	Purpose           string     `json:"purpose"`
	Kind              string     `json:"kind"`
	Title             string     `json:"title"`
	DueAt             time.Time  `json:"dueAt"`
	RemindAt          time.Time  `json:"remindAt"`
	State             string     `json:"state"`
	Version           int64      `json:"version"`
	CreatedAt         time.Time  `json:"createdAt"`
	OwnerID           *uuid.UUID `json:"ownerID"`
	OrgID             uuid.UUID  `json:"orgID"`
	AssignmentStatus  string     `json:"assignmentStatus"`
	AssignmentVersion int64      `json:"assignmentVersion"`
	Overdue           bool       `json:"overdue"`
}

type ReminderSetting struct {
	UserID        uuid.UUID `json:"userID"`
	Frequency     string    `json:"frequency"`
	OffsetMinutes int       `json:"offsetMinutes"`
	QuietStart    int       `json:"quietStart"`
	QuietEnd      int       `json:"quietEnd"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type SalesNotice struct {
	ID        uuid.UUID  `json:"id"`
	TaskID    uuid.UUID  `json:"taskID"`
	UserID    uuid.UUID  `json:"userID"`
	Cycle     string     `json:"cycle"`
	CreatedAt time.Time  `json:"createdAt"`
	ReadAt    *time.Time `json:"readAt"`
}

type LeadView struct {
	Lead          SalesLead     `json:"lead"`
	OpportunityID *uuid.UUID    `json:"opportunityID"`
	History       []SalesChange `json:"history"`
}

type OpportunityView struct {
	Opportunity Opportunity   `json:"opportunity"`
	Members     []uuid.UUID   `json:"members"`
	History     []SalesChange `json:"history"`
}

type CustomerView struct {
	Customer Customer       `json:"customer"`
	Lines    []CustomerLine `json:"lines"`
	Members  []uuid.UUID    `json:"members"`
	History  []SalesChange  `json:"history"`
}

type ActivityView struct {
	Activity       Activity          `json:"activity"`
	OpportunityIDs []uuid.UUID       `json:"opportunityIDs"`
	CustomerID     *uuid.UUID        `json:"customerID"`
	Attachments    []SalesAttachment `json:"attachments"`
	Partial        bool              `json:"partial"`
}

type AttachmentView struct {
	Attachment SalesAttachment `json:"attachment"`
	Content    []byte          `json:"content" swaggertype:"string" format:"byte"`
}

type SalesTaskView struct {
	Task    SalesTask     `json:"task"`
	History []SalesChange `json:"history"`
}

type WorkbenchView struct {
	Tasks   *ListPage[SalesTask] `json:"tasks"`
	Overdue int64                `json:"overdue"`
	Today   int64                `json:"today"`
	Open    int64                `json:"open"`
	Unread  int64                `json:"unread"`
}
