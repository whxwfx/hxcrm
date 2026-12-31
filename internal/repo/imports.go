package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type ImportSourceReader interface {
	GetSource(context.Context, spec.AccessScope, uuid.UUID) (*entity.ImportSource, error)
	ListSources(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.ImportSource], error)
}

type ImportSourceWriter interface {
	InsertSource(context.Context, *entity.ImportSource) error
}

type ImportReader interface {
	GetRow(context.Context, spec.AccessScope, uuid.UUID, int) (*entity.ImportRow, error)
	GetBatch(context.Context, spec.AccessScope, uuid.UUID) (*spec.ImportView, error)
	ListBatches(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.ImportBatch], error)
	ListRows(context.Context, spec.AccessScope, spec.ImportRowQuery) (*spec.ListResult[entity.ImportRow], error)
}

type ImportMatcher interface {
	FindCodes(context.Context, uuid.UUID, []string) (spec.MatchView, error)
	GetTarget(context.Context, uuid.UUID, uuid.UUID) (*entity.Business, error)
}

type ImportWriter interface {
	InsertBatch(context.Context, *entity.ImportBatch, []entity.ImportRow) error
	SetState(context.Context, spec.AccessScope, uuid.UUID, string) error
}

type ImportQueue interface {
	NextChunk(context.Context, int) (*spec.ImportChunk, error)
	UpdateChunk(context.Context, entity.ImportBatch, spec.ImportChanges) error
	Pause(context.Context, entity.ImportBatch, string) error
	ClearExpired(context.Context) error
}

type ImportReviewWriter interface {
	UpdateReviewedRow(context.Context, spec.AccessScope, entity.ImportBatch, spec.ImportChanges) error
}

type ImportRollback interface {
	CountReferences(context.Context, spec.AccessScope, uuid.UUID) (spec.RollbackView, error)
	RestoreVersions(context.Context, spec.AccessScope, uuid.UUID) (spec.RollbackView, error)
}
