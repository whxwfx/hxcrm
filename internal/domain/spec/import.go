package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type SourceInput struct {
	OrgID                     uuid.UUID
	Name, Permission, Purpose string
	Mapping                   map[string]string
	ExpiresAt                 time.Time
}

type PreviewInput struct {
	SourceID    uuid.UUID
	CollectedAt time.Time
	Rows        []map[string]string
}

type ReviewInput struct {
	RowNo              int
	Decision, Evidence string
	BusinessID         *uuid.UUID
	Version            int64
}

type ImportView struct {
	Batch  entity.ImportBatch
	Counts map[string]int64
	Repeat bool
}

type ImportRowQuery struct {
	PageQuery
	BatchID uuid.UUID
	Result  string
}

// MatchView 仅提供本组织可见档案，其他代码冲突不携带主体详情。
type MatchView struct {
	ByCode   map[string]entity.Business
	Occupied map[string]bool
}

type ImportChunk struct {
	Batch  entity.ImportBatch
	Source entity.ImportSource
	Rows   []entity.ImportRow
}

type ImportChanges struct {
	Rows      []entity.ImportRow
	Created   []entity.Business
	Updated   []entity.Business
	Revisions []entity.BusinessRevision
}

type RollbackView struct {
	LaterChanges   int64
	Qualifications int64
	Operations     int64
	Affiliations   int64

	Affected int64
	Blocked  int64
}
