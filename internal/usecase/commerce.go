package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

type ProductCatalog interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.Result[entity.Product], error)
	Create(context.Context, spec.AccessScope, spec.ProductInput) (uuid.UUID, error)
}

func NewProductCatalog(db repo.ProductStore) ProductCatalog { return service.NewProductCatalog(db) }

type QuoteBook interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.Result[entity.Quote], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.QuoteView, error)
	Create(context.Context, spec.AccessScope, spec.QuoteInput) (uuid.UUID, error)
}

func NewQuoteBook(db repo.QuoteStore) QuoteBook { return service.NewQuoteBook(db) }

type ContractLookup interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.Result[entity.Contract], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.ContractView, error)
}

func NewContractLookup(db repo.ContractStore) ContractLookup { return service.NewContractLookup(db) }

type ContractEditor interface {
	Create(context.Context, spec.AccessScope, spec.ContractInput) (uuid.UUID, error)
	Act(context.Context, spec.AccessScope, uuid.UUID, spec.ContractActionInput) error
	Review(context.Context, spec.AccessScope, uuid.UUID, spec.ApprovalInput) error
	Sign(context.Context, spec.AccessScope, uuid.UUID, spec.SignInput) error
}

func NewContractEditor(db repo.ContractStore) ContractEditor { return service.NewContractEditor(db) }

type CooperationLookup interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.Result[entity.Cooperation], error)
	Get(context.Context, spec.AccessScope, uuid.UUID) (*spec.CooperationView, error)
}

func NewCooperationLookup(db repo.CooperationStore) CooperationLookup {
	return service.NewCooperationLookup(db)
}

type CooperationEditor interface {
	Create(context.Context, spec.AccessScope, spec.CooperationInput) (uuid.UUID, error)
	Act(context.Context, spec.AccessScope, uuid.UUID, spec.OperationActionInput) error
	Team(context.Context, spec.AccessScope, uuid.UUID, spec.TeamInput) error
}

func NewCooperationEditor(db repo.CooperationStore, users repo.UserStatusReader) CooperationEditor {
	return service.NewCooperationEditor(db, users)
}

type MetricSources interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.Result[entity.MetricSource], error)
	Create(context.Context, spec.AccessScope, spec.SourceAuthInput) (uuid.UUID, error)
	Bind(context.Context, spec.AccessScope, uuid.UUID, spec.BindingInput) (uuid.UUID, error)
	Bindings(context.Context, spec.AccessScope, uuid.UUID, spec.CommerceQuery) (*spec.Result[entity.MetricBinding], error)
}

func NewMetricSources(db repo.MetricSourceStore) MetricSources { return service.NewMetricSources(db) }

type MetricSync interface {
	List(context.Context, spec.AccessScope, uuid.UUID, spec.CommerceQuery) (*spec.Result[entity.MetricEvent], error)
	Sync(context.Context, spec.AccessScope, uuid.UUID, spec.MetricInput) (*entity.MetricEvent, error)
	Reconcile(context.Context, spec.AccessScope, uuid.UUID, spec.ReconcileInput) (*spec.ReconcileView, error)
}

func NewMetricSync(db repo.MetricEventStore) MetricSync { return service.NewMetricSync(db) }

type MarketAnalysis interface {
	List(context.Context, spec.AccessScope, spec.CommerceQuery) (*spec.Result[entity.MarketSnapshot], error)
	Create(context.Context, spec.AccessScope, spec.MarketInput) (uuid.UUID, error)
	Get(context.Context, spec.AccessScope, uuid.UUID, spec.CommerceQuery) (*spec.MarketView, error)
	Export(context.Context, spec.AccessScope, uuid.UUID) ([]entity.MarketRow, error)
}

func NewMarketAnalysis(db repo.MarketStore) MarketAnalysis { return service.NewMarketAnalysis(db) }
