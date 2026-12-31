package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type BusinessReader interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.ListResult[entity.Business], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.BusinessView, error)
}

type BusinessWriter interface {
	Insert(context.Context, *entity.Business, *entity.BusinessRevision) error
	UpdateVersion(context.Context, spec.AccessScope, entity.Business, entity.BusinessRevision) error
	InsertQualification(context.Context, spec.AccessScope, *entity.Qualification) error
}

type LocationReader interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.ListResult[entity.Location], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.LocationView, error)
}

type LocationWriter interface {
	Insert(context.Context, *entity.Location) error
	InsertOperation(context.Context, spec.AccessScope, *entity.Operation) error
	SetOperationEnd(context.Context, spec.AccessScope, uuid.UUID, time.Time) error
}
