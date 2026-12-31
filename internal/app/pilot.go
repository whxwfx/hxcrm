package app

import (
	"context"
	"log/slog"
	"time"

	"go.uber.org/fx"

	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo/persistent/store"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

func providePilot() fx.Option {
	return fx.Provide(
		fx.Annotate(store.NewCommunicationStore, fx.As(new(repo.CommunicationStore))),
		fx.Annotate(store.NewRuleStore, fx.As(new(repo.RuleStore))),
		fx.Annotate(store.NewCallStore, fx.As(new(repo.CallStore))),
		fx.Annotate(store.NewPilotQueue, fx.As(new(repo.PilotQueue))),
		usecase.NewCommunications, usecase.NewDelivery, usecase.NewCallRecords, usecase.NewAutomation, usecase.NewRuleExecution, usecase.NewPilotWorker, v1.NewPilotRoutes)
}
func registerPilot(lc fx.Lifecycle, w usecase.PilotWorker) {
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())
		go func() {
			defer close(done)
			timer := time.NewTimer(0)
			defer timer.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
				}
				if err := w.Tick(ctx); err != nil && ctx.Err() == nil {
					slog.WarnContext(ctx, "通信与规则轮询未完成")
				}
				timer.Reset(time.Minute)
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error {
		cancel()
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
}
