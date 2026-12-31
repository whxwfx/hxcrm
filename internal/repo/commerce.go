package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type ProductStore interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.ListResult[entity.Product], error)
	Insert(context.Context, spec.AccessScope, *entity.Product) error
}

type QuoteStore interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.ListResult[entity.Quote], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.QuoteView, error)
	Insert(context.Context, spec.AccessScope, *spec.QuoteView) error
}

type ContractStore interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.ListResult[entity.Contract], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.ContractView, error)
	Insert(context.Context, spec.AccessScope, *spec.ContractView) error
	UpdateVersion(context.Context, spec.AccessScope, *spec.ContractView, string, string) error
}

type CooperationStore interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.ListResult[entity.Cooperation], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.CooperationView, error)
	Insert(context.Context, spec.AccessScope, *spec.CooperationView) error
	UpdateVersion(context.Context, spec.AccessScope, *spec.CooperationView, string, string, *uuid.UUID) error
	SetMember(context.Context, spec.AccessScope, uuid.UUID, spec.TeamInput) error
}

type MetricSourceStore interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.ListResult[entity.MetricSource], error)
	Insert(context.Context, spec.AccessScope, *entity.MetricSource) error
	InsertBinding(context.Context, spec.AccessScope, *entity.MetricBinding) error
	Bindings(context.Context, spec.AccessScope, uuid.UUID, spec.CommerceQuery) (*spec.ListResult[entity.MetricBinding], error)
}

type MetricEventStore interface {
	List(context.Context, spec.AccessScope, uuid.UUID, spec.CommerceQuery) (*spec.ListResult[entity.MetricEvent], error)
	InsertEvent(context.Context, spec.AccessScope, *entity.MetricEvent) error
	ResolveBindings(context.Context, spec.AccessScope, uuid.UUID, string, func([]entity.MetricEvent) (*spec.ReconcileView, error)) (*spec.ReconcileView, error)
}

type MarketStore interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.ListResult[entity.MarketSnapshot], error)
	LoadFacts(context.Context, spec.AccessScope, spec.MarketInput, time.Time) (*spec.MarketDataView, error)
	Insert(context.Context, spec.AccessScope, *entity.MarketSnapshot, []entity.MarketRow) error
	Rows(context.Context, spec.AccessScope, uuid.UUID) (*entity.MarketSnapshot, []entity.MarketRow, error)
}
