package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type AssistantFacts interface {
	Load(context.Context, spec.AssistantScope, spec.AssistantInput, []uuid.UUID) (*spec.AssistantContextView, error)
}
type AssistantModel interface {
	Suggest(context.Context, spec.AssistantModelInput) spec.AssistantModelView
}
type AdviceStore interface {
	Insert(context.Context, spec.AssistantScope, *entity.Advice) error
	Get(context.Context, spec.AccessScope, uuid.UUID) (*entity.Advice, error)
	UpdateVersion(context.Context, spec.AssistantScope, *entity.Advice, *entity.SalesTask) error
	Usage(context.Context, spec.AccessScope, uuid.UUID) (*spec.AdviceUsageView, error)
}
