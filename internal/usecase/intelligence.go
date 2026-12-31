package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type IntelSources interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.IntelSource], error)
	Create(context.Context, spec.AccessScope, spec.IntelSourceInput) (uuid.UUID, error)
	Disable(context.Context, spec.AccessScope, uuid.UUID) error
}

func NewIntelSources(db repo.IntelSourceStore) IntelSources { return service.NewIntelSources(db) }

type IntelSubscriptions interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.IntelSubscription], error)
	Create(context.Context, spec.AccessScope, spec.IntelSubscriptionInput) (uuid.UUID, error)
	Cancel(context.Context, spec.AccessScope, uuid.UUID) error
}

func NewIntelSubscriptions(db repo.IntelSubscriptionStore) IntelSubscriptions {
	return service.NewIntelSubscriptions(db)
}

type IntelEvents interface {
	List(context.Context, spec.AccessScope, spec.IntelQuery) (*spec.Result[entity.IntelEvent], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.IntelEventView, error)
	Articles(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.Result[entity.IntelArticle], error)
	Record(context.Context, spec.AccessScope, spec.IntelArticleInput) (*spec.IntelReceiptView, error)
}

func NewIntelEvents(db repo.IntelEventStore) IntelEvents { return service.NewIntelEvents(db) }

type IntelReview interface {
	Candidates(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.Result[entity.IntelImpact], error)
	List(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.Result[entity.IntelImpact], error)
	Decide(context.Context, spec.AccessScope, uuid.UUID, spec.IntelDecisionInput) error
}

func NewIntelReview(db repo.IntelImpactStore) IntelReview { return service.NewIntelReview(db) }

type IntelInbox interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.Result[entity.IntelNotice], error)
	SetRead(context.Context, spec.AccessScope, uuid.UUID) error
}

func NewIntelInbox(db repo.IntelNoticeStore) IntelInbox { return service.NewIntelInbox(db) }
