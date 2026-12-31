package app

import (
	"go.uber.org/fx"

	"github.com/whxwfx/hxgoai-scaffold/config"
	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/webapi"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func provideAssistant() fx.Option {
	return fx.Provide(
		fx.Annotate(store.NewAssistantFacts, fx.As(new(repo.AssistantFacts))),
		fx.Annotate(store.NewAdviceStore, fx.As(new(repo.AdviceStore))),
		usecase.NewAssistantAnalysis, usecase.NewAdviceReview, v1.NewAssistantRoutes,
	)
}
func assistantModel(c *config.Config) repo.AssistantModel {
	x := c.HXGoAI
	return webapi.NewHXGoAI(x.BaseURL, x.APIKey, x.Model, x.Timeout, x.MicrosPerK, x.MaxMicros)
}
