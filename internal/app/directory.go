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

func provideDirectory() fx.Option {
	return fx.Options(fx.Provide(
		fx.Annotate(store.NewBusinessReader, fx.As(new(repo.BusinessReader))),
		fx.Annotate(store.NewBusinessWriter, fx.As(new(repo.BusinessWriter))),
		fx.Annotate(store.NewLocationReader, fx.As(new(repo.LocationReader))),
		fx.Annotate(store.NewLocationWriter, fx.As(new(repo.LocationWriter))),
		fx.Annotate(store.NewPersonReader, fx.As(new(repo.PersonReader))),
		fx.Annotate(store.NewPersonWriter, fx.As(new(repo.PersonWriter))),
		fx.Annotate(store.NewContactReader, fx.As(new(repo.ContactReader))),
		fx.Annotate(store.NewContactWriter, fx.As(new(repo.ContactWriter))),
		fx.Annotate(store.NewImportSourceReader, fx.As(new(repo.ImportSourceReader))),
		fx.Annotate(store.NewImportSourceWriter, fx.As(new(repo.ImportSourceWriter))),
		fx.Annotate(store.NewImportReader, fx.As(new(repo.ImportReader))),
		fx.Annotate(store.NewImportMatcher, fx.As(new(repo.ImportMatcher))),
		fx.Annotate(store.NewImportWriter, fx.As(new(repo.ImportWriter))),
		fx.Annotate(store.NewImportQueue, fx.As(new(repo.ImportQueue))),
		fx.Annotate(store.NewImportReviewWriter, fx.As(new(repo.ImportReviewWriter))),
		fx.Annotate(store.NewImportRollback, fx.As(new(repo.ImportRollback))),
		usecase.NewBusinessLookup,
		usecase.NewBusinessEditor,
		usecase.NewLocationLookup,
		usecase.NewLocationEditor,
		usecase.NewPersonLookup,
		usecase.NewPersonEditor,
		usecase.NewContactLookup,
		usecase.NewContactEditor,
		usecase.NewSourceSetup,
		usecase.NewImportLookup,
		usecase.NewImportSubmission,
		usecase.NewImportReview,
		usecase.NewImportRecovery,
		usecase.NewImportWorker,
		v1.NewDirectoryRoutes, v1.NewPersonRoutes, v1.NewImportsRoutes,
	),
		fx.Invoke(registerImportWorker))
}

// 启动和关闭由 Fx 管理。任务本身持久化在 PostgreSQL，重启后从原游标继续。
func registerImportWorker(lc fx.Lifecycle, worker usecase.ImportWorker) {
	var stop context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			var ctx context.Context
			ctx, stop = context.WithCancel(context.Background())
			go func() { defer close(done); runImports(ctx, worker) }()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			stop()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
}

func runImports(ctx context.Context, worker usecase.ImportWorker) {
	tick := time.NewTimer(0)
	defer tick.Stop()
	var cleanup time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if !time.Now().Before(cleanup) {
			if err := worker.Cleanup(ctx); err != nil && ctx.Err() == nil {
				slog.ErrorContext(ctx, "清理过期的名单和联系方式失败")
			}
			cleanup = time.Now().Add(time.Hour)
		}
		processed, err := worker.Step(ctx)
		switch {
		case err != nil:
			if ctx.Err() == nil {
				slog.WarnContext(ctx, "导入暂不可用，将保留进度重试")
			}
			tick.Reset(5 * time.Second)
		case processed:
			tick.Reset(10 * time.Millisecond)
		default:
			tick.Reset(time.Second)
		}
	}
}
