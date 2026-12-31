package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type ResponsibilityLookup interface {
	List(context.Context, spec.AccessScope, spec.ResponsibilityQuery) (*spec.Result[entity.Responsibility], error)
	History(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.Result[entity.ResponsibilityChange], error)
}

func NewResponsibilityLookup(r repo.ResponsibilityReader) ResponsibilityLookup {
	return service.NewResponsibilityLookup(r)
}

type ResponsibilityManagement interface {
	Register(context.Context, spec.AccessScope, spec.RegisterResponsibilityInput) (uuid.UUID, error)
	ReleaseInactive(context.Context, spec.AccessScope, uuid.UUID) (int64, error)
	Transfer(context.Context, spec.AccessScope, spec.TransferInput) error
}

func NewResponsibilityManagement(w repo.ResponsibilityWriter, users repo.UserStatusReader) ResponsibilityManagement {
	return service.NewResponsibilityManagement(w, users)
}

type Receipt interface {
	Accept(context.Context, spec.AccessScope, uuid.UUID, int64) error
}

func NewReceipt(w repo.ResponsibilityWriter) Receipt { return service.NewReceipt(w) }
