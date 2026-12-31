package entity

import (
	"time"

	"github.com/google/uuid"
)

type AdviceEvidence struct {
	Kind              string
	ID                uuid.UUID
	Version           int64
	AssignmentVersion int64
	Source            string
	Detail            string
	Signal            string
}

type Advice struct {
	ID            uuid.UUID
	OrgID         uuid.UUID
	ActorID       uuid.UUID
	BusinessID    uuid.UUID
	LineID        uuid.UUID
	Tool          string
	SubjectID     uuid.UUID
	OpportunityID *uuid.UUID
	Path          []uuid.UUID      `gorm:"serializer:json"`
	Facts         []AdviceEvidence `gorm:"serializer:json"`
	Refs          []int            `gorm:"serializer:json"`
	Title         string
	Kind          string
	State         string
	Failure       string
	Model         string
	Template      string
	Tokens        int64
	CostMicros    int64
	Steps         int
	Manual        bool
	RequestID     string
	CreatedAt     time.Time
	Version       int64
	TaskID        *uuid.UUID
	DecidedBy     *uuid.UUID
	DecidedAt     *time.Time
	Note          string
}

func (Advice) TableName() string { return "crm_assistant_advice" }
