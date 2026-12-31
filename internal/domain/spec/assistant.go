package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type AssistantInput struct {
	Tool          string
	BusinessID    uuid.UUID
	LineID        uuid.UUID
	SubjectID     uuid.UUID
	OpportunityID *uuid.UUID
}

type ManualAdviceInput struct {
	Version int64
	Title   string
	Kind    string
	Refs    []int
}

type AdviceDecisionInput struct {
	Version int64
	Action  string
	Note    string
	DueAt   *time.Time
}

type AssistantScope struct {
	Access                                                             AccessScope
	Tool, Directory, Sales, Relations, Intel, Commerce, Market, Follow *AccessScope
}
type AssistantContextView struct {
	OrgID uuid.UUID
	Facts []entity.AdviceEvidence
}
type AssistantModelInput struct {
	Tool    string
	Signals []string
}
type AssistantModelView struct {
	Model, Template, Failure, Choice string
	Tokens, CostMicros               int64
	Steps                            int
	Refs                             []int
}
type AdviceUsageView struct {
	Requests, ModelCalls, Tokens, CostMicros, Confirmed int64
	CostPerConfirmedMicros                              *int64
}
