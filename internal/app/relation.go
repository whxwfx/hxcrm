package app

import (
	"go.uber.org/fx"

	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func provideRelations() fx.Option {
	return fx.Provide(
		fx.Annotate(store.NewBrandReader, fx.As(new(repo.BrandReader))),
		fx.Annotate(store.NewBrandWriter, fx.As(new(repo.BrandWriter))),
		fx.Annotate(store.NewRelationReader, fx.As(new(repo.RelationReader))),
		fx.Annotate(store.NewRelationWriter, fx.As(new(repo.RelationWriter))),
		fx.Annotate(store.NewGraphReader, fx.As(new(repo.GraphReader))),
		usecase.NewBrandLookup, usecase.NewBrandEditor, usecase.NewRelationLookup, usecase.NewRelationEditor, usecase.NewRelationReview, usecase.NewPathLookup,
		v1.NewRelationRoutes,
	)
}
