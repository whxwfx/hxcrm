package app

import (
	"go.uber.org/fx"

	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func provideIntelligence() fx.Option {
	return fx.Provide(
		fx.Annotate(store.NewIntelSourceStore, fx.As(new(repo.IntelSourceStore))),
		fx.Annotate(store.NewIntelSubscriptionStore, fx.As(new(repo.IntelSubscriptionStore))),
		fx.Annotate(store.NewIntelEventStore, fx.As(new(repo.IntelEventStore))),
		fx.Annotate(store.NewIntelImpactStore, fx.As(new(repo.IntelImpactStore))),
		fx.Annotate(store.NewIntelNoticeStore, fx.As(new(repo.IntelNoticeStore))),
		usecase.NewIntelSources,
		usecase.NewIntelSubscriptions,
		usecase.NewIntelEvents,
		usecase.NewIntelReview,
		usecase.NewIntelInbox,
		v1.NewIntelligenceRoutes,
	)
}
