package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type SourceSetup interface {
	Create(context.Context, spec.AccessScope, spec.SourceInput) (uuid.UUID, error)
}

func NewSourceSetup(writer repo.ImportSourceWriter) SourceSetup {
	return service.NewSourceSetup(writer)
}

type ImportLookup interface {
	Sources(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.ImportSource], error)
	Batches(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.ImportBatch], error)
	Batch(context.Context, spec.AccessScope, uuid.UUID) (*spec.ImportView, error)
	Rows(context.Context, spec.AccessScope, spec.ImportRowQuery) (*spec.Result[entity.ImportRow], error)
}

func NewImportLookup(sources repo.ImportSourceReader, reader repo.ImportReader) ImportLookup {
	return service.NewImportLookup(sources, reader)
}

type ImportSubmission interface {
	Preview(context.Context, spec.AccessScope, spec.PreviewInput) (uuid.UUID, error)
	Commit(context.Context, spec.AccessScope, uuid.UUID) error
	Cancel(context.Context, spec.AccessScope, uuid.UUID) error
}

func NewImportSubmission(sources repo.ImportSourceReader, matcher repo.ImportMatcher, writer repo.ImportWriter) ImportSubmission {
	return service.NewImportSubmission(sources, matcher, writer)
}

type ImportReview interface {
	Review(context.Context, spec.AccessScope, uuid.UUID, spec.ReviewInput) error
}

func NewImportReview(reader repo.ImportReader, sources repo.ImportSourceReader, matcher repo.ImportMatcher, writer repo.ImportReviewWriter) ImportReview {
	return service.NewImportReview(reader, sources, matcher, writer)
}

type ImportRecovery interface {
	Impact(context.Context, spec.AccessScope, uuid.UUID) (spec.RollbackView, error)
	Rollback(context.Context, spec.AccessScope, uuid.UUID) (spec.RollbackView, error)
}

func NewImportRecovery(store repo.ImportRollback) ImportRecovery {
	return service.NewImportRecovery(store)
}

type ImportWorker interface {
	Step(context.Context) (bool, error)
	Cleanup(context.Context) error
}

func NewImportWorker(queue repo.ImportQueue, matcher repo.ImportMatcher, policies repo.PolicyReader, users repo.UserStatusReader) ImportWorker {
	return service.NewImportWorker(queue, matcher, policies, users)
}
