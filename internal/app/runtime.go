package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/config"
)

const lifecycleTimeout = 30 * time.Second

// Runtime coordinates the HTTP service and background jobs.
type Runtime struct {
	cfg       *config.Config
	ctx       context.Context
	cancel    context.CancelFunc
	started   chan struct{}
	container *Container
	startErr  error
	closeLog  func() error
}

func NewRuntime(cfg *config.Config) *Runtime {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	return &Runtime{
		cfg: cfg, ctx: ctx, cancel: cancel,
		started: make(chan struct{}),
	}
}

func (r *Runtime) StartHTTPServer() {
	defer close(r.started)
	timeout := lifecycleTimeout
	if server := r.cfg.GetServerConfig(); server != nil && server.StartupTimeout > 0 {
		timeout = server.StartupTimeout
	}
	ctx, cancel := context.WithTimeout(r.ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		r.startErr = err
		return
	}
	r.closeLog, r.startErr = startLogging(r.cfg)
	if r.startErr != nil {
		return
	}
	r.container = newContainer(ctx, r.cfg)
	r.startErr = r.container.start(ctx)
	if r.startErr == nil {
		announceReady(r.cfg)
	}
}

func (r *Runtime) WaitForShutdown() error {
	defer r.cancel()
	<-r.started
	var runErr error
	if r.startErr != nil {
		if r.ctx.Err() == nil || !errors.Is(r.startErr, context.Canceled) {
			runErr = fmt.Errorf("启动失败: %w", r.startErr)
		}
	} else {
		select {
		case <-r.ctx.Done():
		case stop := <-r.container.app.Wait():
			if stop.ExitCode != 0 {
				runErr = fmt.Errorf("应用请求以状态 %d 退出", stop.ExitCode)
			}
		case err := <-r.container.server.Notify():
			if err != nil {
				runErr = fmt.Errorf("HTTP 服务退出: %w", err)
			}
		}
	}
	r.cancel()
	timeout := lifecycleTimeout
	if server := r.cfg.GetServerConfig(); server != nil && server.ShutdownTimeout > 0 {
		timeout = server.ShutdownTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if r.container != nil {
		runErr = errors.Join(runErr, r.container.stop(ctx))
	}
	if r.closeLog != nil {
		if runErr != nil {
			slog.Error("应用退出", "error", runErr)
		}
		runErr = errors.Join(runErr, r.closeLog())
	}
	return runErr
}
