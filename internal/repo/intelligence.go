package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type IntelSourceStore interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.IntelSource], error)
	Insert(context.Context, spec.AccessScope, *entity.IntelSource) error
	Disable(context.Context, spec.AccessScope, uuid.UUID) error
}

type IntelSubscriptionStore interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.IntelSubscription], error)
	Insert(context.Context, spec.AccessScope, *entity.IntelSubscription) error
	Cancel(context.Context, spec.AccessScope, uuid.UUID) error
}

type IntelEventStore interface {
	List(context.Context, spec.AccessScope, spec.IntelQuery) (*spec.ListResult[entity.IntelEvent], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.IntelEventView, error)
	Articles(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.ListResult[entity.IntelArticle], error)
	InsertArticle(context.Context, spec.AccessScope, string, *entity.IntelEvent, *entity.IntelArticle) (*spec.IntelReceiptView, error)
}

type IntelImpactStore interface {
	Candidates(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.ListResult[entity.IntelImpact], error)
	List(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.ListResult[entity.IntelImpact], error)
	UpdateEdition(context.Context, spec.AccessScope, uuid.UUID, spec.IntelDecisionInput, func(*spec.IntelReviewView) (*spec.IntelDecisionView, error)) error
}

type IntelNoticeStore interface {
	List(context.Context, spec.AccessScope, spec.PageQuery) (*spec.ListResult[entity.IntelNotice], error)
	SetRead(context.Context, spec.AccessScope, uuid.UUID) error
}
