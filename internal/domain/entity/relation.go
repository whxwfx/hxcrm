package entity

import (
	"time"

	"github.com/google/uuid"
)

type Brand struct {
	DirectoryRecord `gorm:"embedded"`
	RequestID       string
}

func (Brand) TableName() string { return "crm_brands" }

// RelationState 在主表缓存当前值，在日志中保存每个版本的结果。
type RelationState struct {
	Version      int64
	State        string
	EndDate      *time.Time
	ProofVersion *int64
}
type Relation struct {
	ID                 uuid.UUID
	OrgID              uuid.UUID
	OwnerID            uuid.UUID
	FromType           string
	FromID             uuid.UUID
	ToType             string
	ToID               uuid.UUID
	Kind               string
	RatioBPS           *int
	ParticipationScope string
	StartDate          time.Time
	DiscoveredAt       time.Time
	CreatedAt          time.Time
	RelationState      `gorm:"embedded"`
}

func (Relation) TableName() string { return "crm_relations" }

type RelationChange struct {
	RelationID    uuid.UUID
	RelationState `gorm:"embedded"`
	Action        string
	Note          string
	Source        string
	Basis         string
	Confidence    int
	Inferred      bool
	DiscoveredAt  *time.Time
	ActorID       uuid.UUID
	RequestID     string
	CreatedAt     time.Time
}

func (RelationChange) TableName() string { return "crm_relation_changes" }
