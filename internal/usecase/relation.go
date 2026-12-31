package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type BrandLookup interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.Result[entity.Brand], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (entity.Brand, error)
}

func NewBrandLookup(r repo.BrandReader) BrandLookup { return service.NewBrandLookup(r) }

type BrandEditor interface {
	Create(context.Context, spec.AccessScope, uuid.UUID, string) (uuid.UUID, error)
}

func NewBrandEditor(w repo.BrandWriter) BrandEditor { return service.NewBrandEditor(w) }

type RelationLookup interface {
	List(context.Context, spec.AccessScope, spec.RelationQuery) (*spec.Result[entity.Relation], error)
	Get(context.Context, spec.AccessScope, uuid.UUID, spec.RelationFilter) (*spec.RelationView, error)
}

func NewRelationLookup(r repo.RelationReader) RelationLookup { return service.NewRelationLookup(r) }

type RelationEditor interface {
	Create(context.Context, spec.AccessScope, spec.RelationInput) (uuid.UUID, error)
	AddEvidence(context.Context, spec.AccessScope, uuid.UUID, int64, spec.EvidenceInput) error
	End(context.Context, spec.AccessScope, uuid.UUID, int64, time.Time, string) error
}

func NewRelationEditor(r repo.RelationReader, w repo.RelationWriter) RelationEditor {
	return service.NewRelationEditor(r, w)
}

type RelationReview interface {
	Review(context.Context, spec.AccessScope, uuid.UUID, spec.RelationReviewInput) error
}

func NewRelationReview(r repo.RelationReader, w repo.RelationWriter) RelationReview {
	return service.NewRelationReview(r, w)
}

type PathLookup interface {
	Explore(context.Context, spec.AccessScope, spec.PathQuery) (*spec.PathView, error)
}

func NewPathLookup(r repo.GraphReader) PathLookup { return service.NewPathLookup(r) }
