package response

import (
	"time"

	"github.com/google/uuid"
)

type AdviceEvidence struct {
	Kind              string    `json:"kind"`
	ID                uuid.UUID `json:"id"`
	Version           int64     `json:"version"`
	AssignmentVersion int64     `json:"assignmentVersion"`
	Source            string    `json:"source"`
	Detail            string    `json:"detail"`
}

type Advice struct {
	Profile       []AdviceEvidence `json:"profile"`
	ID            uuid.UUID        `json:"id"`
	OrgID         uuid.UUID        `json:"orgID"`
	ActorID       uuid.UUID        `json:"actorID"`
	BusinessID    uuid.UUID        `json:"businessID"`
	LineID        uuid.UUID        `json:"lineID"`
	Tool          string           `json:"tool"`
	SubjectID     uuid.UUID        `json:"subjectID"`
	OpportunityID *uuid.UUID       `json:"opportunityID"`
	Facts         []AdviceEvidence `json:"facts"`
	Refs          []int            `json:"refs"`
	Title         string           `json:"title"`
	Kind          string           `json:"kind"`
	State         string           `json:"state"`
	Failure       string           `json:"failure"`
	Model         string           `json:"model"`
	Template      string           `json:"template"`
	Tokens        int64            `json:"tokens"`
	CostMicros    int64            `json:"costMicros"`
	Steps         int              `json:"steps"`
	Manual        bool             `json:"manual"`
	RequestID     string           `json:"requestID"`
	CreatedAt     time.Time        `json:"createdAt" format:"date-time"`
	Version       int64            `json:"version"`
	TaskID        *uuid.UUID       `json:"taskID"`
	DecidedBy     *uuid.UUID       `json:"decidedBy"`
	DecidedAt     *time.Time       `json:"decidedAt" format:"date-time"`
	Note          string           `json:"note"`
}

type AssistantContextView struct {
	OrgID uuid.UUID        `json:"orgID"`
	Facts []AdviceEvidence `json:"facts"`
}

type AdviceUsageView struct {
	Requests               int64  `json:"requests"`
	ModelCalls             int64  `json:"modelCalls"`
	Tokens                 int64  `json:"tokens"`
	CostMicros             int64  `json:"costMicros"`
	Confirmed              int64  `json:"confirmed"`
	CostPerConfirmedMicros *int64 `json:"costPerConfirmedMicros"`
}
