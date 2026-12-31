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

type BusinessLookup interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.Result[entity.Business], error)
	Get(context.Context, spec.AccessScope, uuid.UUID, *time.Time) (*spec.BusinessView, error)
}

func NewBusinessLookup(reader repo.BusinessReader) BusinessLookup {
	return service.NewBusinessLookup(reader)
}

type BusinessEditor interface {
	Create(context.Context, spec.AccessScope, spec.BusinessInput) (uuid.UUID, error)
	Edit(context.Context, spec.AccessScope, uuid.UUID, spec.BusinessEditInput) error
	Qualify(context.Context, spec.AccessScope, entity.Qualification) (uuid.UUID, error)
}

func NewBusinessEditor(reader repo.BusinessReader, writer repo.BusinessWriter) BusinessEditor {
	return service.NewBusinessEditor(reader, writer)
}

type LocationLookup interface {
	List(context.Context, spec.AccessScope, spec.DirectoryQuery) (*spec.Result[entity.Location], error)
	Get(context.Context, spec.AccessScope, uuid.UUID, *time.Time) (*spec.LocationView, error)
}

func NewLocationLookup(reader repo.LocationReader) LocationLookup {
	return service.NewLocationLookup(reader)
}

type LocationEditor interface {
	Create(context.Context, spec.AccessScope, entity.Location) (uuid.UUID, error)
	Open(context.Context, spec.AccessScope, entity.Operation) (uuid.UUID, error)
	End(context.Context, spec.AccessScope, uuid.UUID, time.Time) error
}

func NewLocationEditor(writer repo.LocationWriter) LocationEditor {
	return service.NewLocationEditor(writer)
}
