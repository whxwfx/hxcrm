package app

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/scheduler"
)

const schedulerMethodContributorGroup = `group:"scheduler_method_contributors"`

func ProvideTaskScheduler() fx.Option {
	return fx.Options(
		fx.Provide(func(log *zap.Logger) scheduler.Engine {
			return scheduler.NewWithLogger(context.Background(), log.Named("scheduler"))
		}),
		fx.Provide(
			fx.Annotate(
				provideEventMethodContributor,
				fx.ParamTags(`name:"eventHealth"`),
				fx.As(new(scheduler.MethodContributor)),
				fx.ResultTags(schedulerMethodContributorGroup),
			),
		),
	)
}

type eventMethods struct{ management usecase.TaskProvider }

func (m eventMethods) RegisterMethods(reg scheduler.MethodRegistrar) error {
	return reg.RegisterMethod("events.health", "检查事件中心与消费队列健康状态", m.management.Task())
}

func provideEventMethodContributor(health usecase.TaskProvider) scheduler.MethodContributor {
	if health == nil {
		return nil
	}
	return eventMethods{health}
}

type schedulerMethodContributorsIn struct {
	fx.In
	Contributors []scheduler.MethodContributor `group:"scheduler_method_contributors"`
}

func applySchedulerMethodContributors(eng scheduler.Engine, in schedulerMethodContributorsIn, log *zap.SugaredLogger) error {
	if err := scheduler.ApplyMethodContributors(eng, in.Contributors...); err != nil {
		return err
	}
	if log != nil {
		log.Infow("scheduler methods registered",
			"contributors", len(in.Contributors),
			"methods", len(eng.ListMethods()),
		)
	}
	return nil
}
