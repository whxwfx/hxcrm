package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events/handles"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/scheduler"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

func registerLifecycle(
	lc fx.Lifecycle,
	log *zap.SugaredLogger,
	queue mq.MQLifecycle,
	bus events.EventBus,
	engine scheduler.Engine,
	tasks usecase.TaskLoader,
	server *httpserver.GinServer,
) {
	if queue != nil {
		lc.Append(fx.Hook{
			OnStart: func(ctx context.Context) error {
				if err := queue.WaitForConnection(ctx); err != nil {
					queue.Close()
					return fmt.Errorf("连接消息队列: %w", err)
				}
				return nil
			},
			OnStop: func(ctx context.Context) error {
				done := make(chan struct{})
				go func() { defer close(done); queue.Close() }()
				select {
				case <-done:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			},
		})
	}
	if bus != nil {
		var cancel context.CancelFunc
		lc.Append(fx.Hook{
			OnStart: func(context.Context) error {
				ctx, stop := context.WithCancel(context.Background())
				if err := bus.Start(ctx); err != nil {
					stop()
					return errors.Join(err, bus.Close())
				}
				cancel = stop
				if err := handles.RegisterAll(bus, log); err != nil {
					return errors.Join(err, bus.Stop(), bus.Close(), stopErr(cancel))
				}
				if log != nil {
					log.Info("event handlers registered")
				}
				return nil
			},
			OnStop: func(ctx context.Context) error {
				if b, ok := bus.(interface{ StopContext(context.Context) error }); ok {
					defer cancel()
					return b.StopContext(ctx)
				}
				err := bus.Stop()
				if cancel != nil {
					cancel()
				}
				return errors.Join(err, bus.Close())
			},
		})
	}
	if engine != nil {
		var stopSync context.CancelFunc
		var syncDone chan struct{}
		lc.Append(fx.Hook{
			OnStart: func(ctx context.Context) error {
				if tasks != nil {
					online, err := tasks.Load(ctx)
					if err != nil {
						if errors.Is(err, scheduler.ErrBuiltinLoad) {
							log.Errorw("内置任务加载失败", "online", online, "error", err)
							return err
						}
						log.Warnw("加载定时任务失败", "online", online, "error", err)
					}
				}
				if err := engine.Start(); err != nil {
					return fmt.Errorf("启动调度器: %w", err)
				}
				if tasks != nil {
					var syncCtx context.Context
					syncCtx, stopSync = context.WithCancel(context.Background())
					syncDone = make(chan struct{})
					go func() {
						defer close(syncDone)
						timer := time.NewTicker(5 * time.Second)
						defer timer.Stop()
						for {
							select {
							case <-syncCtx.Done():
								return
							case <-timer.C:
								poll, cancel := context.WithTimeout(syncCtx, 4*time.Second)
								_, err := tasks.Load(poll)
								cancel()
								if err != nil && syncCtx.Err() == nil {
									log.Warnw("任务同步失败", "error", err)
								}
							}
						}
					}()
				}
				return nil
			},
			OnStop: func(ctx context.Context) error {
				if stopSync != nil {
					stopSync()
					select {
					case <-syncDone:
					case <-ctx.Done():
					}
				}
				return engine.Stop(ctx)
			},
		})
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			return server.Listen()
		},
		OnStop: server.ShutdownContext,
	})
}

func stopErr(cancel context.CancelFunc) error {
	if cancel != nil {
		cancel()
	}
	return nil
}
