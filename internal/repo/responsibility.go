package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type ResponsibilityReader interface {
	List(context.Context, spec.AccessScope, spec.ResponsibilityQuery) (*spec.ListResult[entity.Responsibility], error)
	ListChanges(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.ListResult[entity.ResponsibilityChange], error)
}

type ResponsibilityWriter interface {
	Insert(context.Context, spec.AccessScope, *entity.Responsibility) error
	SetOwnerByVersion(context.Context, spec.AccessScope, spec.TransferInput) error
	SetAssignedByVersion(context.Context, spec.AccessScope, uuid.UUID, int64) error
	ClearOwner(context.Context, spec.AccessScope, uuid.UUID) (int64, error)
}
