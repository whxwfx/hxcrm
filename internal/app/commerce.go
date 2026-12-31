package app

import (
	"go.uber.org/fx"

	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func provideCommerce() fx.Option {
	return fx.Provide(
		fx.Annotate(store.NewProductStore, fx.As(new(repo.ProductStore))),
		fx.Annotate(store.NewQuoteStore, fx.As(new(repo.QuoteStore))),
		fx.Annotate(store.NewContractStore, fx.As(new(repo.ContractStore))),
		fx.Annotate(store.NewCooperationStore, fx.As(new(repo.CooperationStore))),
		fx.Annotate(store.NewMetricSourceStore, fx.As(new(repo.MetricSourceStore))),
		fx.Annotate(store.NewMetricEventStore, fx.As(new(repo.MetricEventStore))),
		fx.Annotate(store.NewMarketStore, fx.As(new(repo.MarketStore))),
		usecase.NewProductCatalog,
		usecase.NewQuoteBook,
		usecase.NewContractLookup,
		usecase.NewContractEditor,
		usecase.NewCooperationLookup,
		usecase.NewCooperationEditor,
		usecase.NewMetricSources,
		usecase.NewMetricSync,
		usecase.NewMarketAnalysis,
		v1.NewCommerceRoutes,
	)
}
