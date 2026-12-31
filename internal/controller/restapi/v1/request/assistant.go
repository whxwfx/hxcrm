package request

import (
	"time"

	"github.com/google/uuid"
)

type AssistantInput struct {
	Tool          string     `json:"tool" binding:"required" enums:"profile,policy,relationship,activity,contract,market,visit"`
	BusinessID    uuid.UUID  `json:"businessID" binding:"required"`
	LineID        uuid.UUID  `json:"lineID" binding:"required"`
	SubjectID     uuid.UUID  `json:"subjectID" binding:"required"`
	OpportunityID *uuid.UUID `json:"opportunityID"`
}

type ManualAdviceInput struct {
	Version int64  `json:"version" binding:"required"`
	Title   string `json:"title" binding:"required"`
	Kind    string `json:"kind" binding:"required" enums:"todo,visit"`
	Refs    []int  `json:"refs" binding:"required"`
}

type AdviceDecisionInput struct {
	Version int64      `json:"version" binding:"required"`
	Action  string     `json:"action" binding:"required" enums:"confirm,reject,invalidate"`
	Note    string     `json:"note" binding:"required"`
	DueAt   *time.Time `json:"dueAt" format:"date-time"`
}
