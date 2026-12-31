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

func provideSales() fx.Option {
	return fx.Options(fx.Provide(
		fx.Annotate(store.NewSalesLineStore, fx.As(new(repo.SalesLineStore))),
		fx.Annotate(store.NewLeadStore, fx.As(new(repo.LeadStore))),
		fx.Annotate(store.NewOpportunityStore, fx.As(new(repo.OpportunityStore))),
		fx.Annotate(store.NewCustomerStore, fx.As(new(repo.CustomerStore))),
		fx.Annotate(store.NewSalesMemberStore, fx.As(new(repo.SalesMemberStore))),
		fx.Annotate(store.NewActivityStore, fx.As(new(repo.ActivityStore))),
		fx.Annotate(store.NewAttachmentStore, fx.As(new(repo.AttachmentStore))),
		fx.Annotate(store.NewSalesTaskStore, fx.As(new(repo.SalesTaskStore))),
		fx.Annotate(store.NewWorkbenchStore, fx.As(new(repo.WorkbenchStore))),
		fx.Annotate(store.NewNoticeStore, fx.As(new(repo.NoticeStore))),
		fx.Annotate(store.NewReminderStore, fx.As(new(repo.ReminderStore))),
		usecase.NewLineCatalog,
		usecase.NewLeadLookup,
		usecase.NewLeadEditor,
		usecase.NewOpportunityLookup,
		usecase.NewOpportunityCreation,
		usecase.NewOpportunityEditor,
		usecase.NewCustomerLookup,
		usecase.NewCustomerEditor,
		usecase.NewSalesCollaboration,
		usecase.NewActivityLookup,
		usecase.NewActivityEditor,
		usecase.NewAttachmentAccess,
		usecase.NewSalesTaskLookup,
		usecase.NewSalesTaskEditor,
		usecase.NewWorkbench,
		usecase.NewInbox,
		usecase.NewReminderWorker,
		v1.NewSalesRoutes,
	), fx.Invoke(registerReminders))
}

func registerReminders(lc fx.Lifecycle, w usecase.ReminderWorker) {
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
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
					n, err := w.Run(ctx, time.Now().UTC())
					if err != nil && ctx.Err() == nil {
						slog.WarnContext(ctx, "站内提醒处理未完成，稍后重试", "sent", n)
					}
					timer.Reset(time.Minute)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
}
