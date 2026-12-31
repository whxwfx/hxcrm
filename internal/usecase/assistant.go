package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type AssistantAnalysis interface {
	Preview(context.Context, spec.AccessScope, spec.AssistantInput) (*spec.AssistantContextView, error)
	Generate(context.Context, spec.AccessScope, spec.AssistantInput) (*entity.Advice, error)
}

func NewAssistantAnalysis(f repo.AssistantFacts, g repo.GraphReader, p repo.PolicyReader, m repo.AssistantModel, d repo.AdviceStore) AssistantAnalysis {
	return service.NewAssistantAnalysis(f, g, p, m, d)
}

type AdviceReview interface {
	Get(context.Context, spec.AccessScope, uuid.UUID) (*entity.Advice, error)
	Manual(context.Context, spec.AccessScope, uuid.UUID, spec.ManualAdviceInput) (*entity.Advice, error)
	Decide(context.Context, spec.AccessScope, uuid.UUID, spec.AdviceDecisionInput) (*entity.Advice, error)
	Usage(context.Context, spec.AccessScope, uuid.UUID) (*spec.AdviceUsageView, error)
}

func NewAdviceReview(f repo.AssistantFacts, p repo.PolicyReader, d repo.AdviceStore) AdviceReview {
	return service.NewAdviceReview(f, p, d)
}
