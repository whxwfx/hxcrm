package scheduler

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

// Engine 调度引擎：方法注册表 + 生命周期 + 运行查询。
// 领域只注册方法；前端定义的调度条目通过 TaskAdmin 挂载并调用已注册方法。
type Engine interface {
	MethodRegistrar
	IsBuiltin(string) bool
	Start() error
	Stop(ctx context.Context) error
	Trigger(ctx context.Context, code string) (logID string, err error)
	Health() Health
	ListMethods() []MethodInfo
	Stats() []TaskStatsView
	Underlying() *pkgtask.Scheduler
}

type engine struct {
	*methodRegistrar
	inner *pkgtask.Scheduler
}

// New 创建调度引擎。
func New(parent context.Context) Engine { return NewWithLogger(parent, zap.L()) }
func NewWithLogger(parent context.Context, log *zap.Logger) Engine {
	if parent == nil {
		parent = context.Background()
	}
	inner := pkgtask.NewSchedulerWithLogger(parent, log)
	return &engine{
		methodRegistrar: newMethodRegistrar(inner),
		inner:           inner,
	}
}

func (e *engine) Start() error {
	if e == nil || e.inner == nil {
		return fmt.Errorf("scheduler engine is nil")
	}
	return e.inner.Start()
}

func (e *engine) Stop(ctx context.Context) error {
	if e == nil || e.inner == nil {
		return nil
	}
	if ctx == nil {
		e.inner.Stop()
		return nil
	}
	return e.inner.Shutdown(ctx)
}

func (e *engine) Trigger(ctx context.Context, code string) (string, error) {
	if e == nil || e.inner == nil {
		return "", fmt.Errorf("scheduler engine is nil")
	}
	return e.inner.RunNowContext(ctx, code)
}

func (e *engine) Health() Health {
	h := Health{}
	if e == nil || e.inner == nil {
		return h
	}
	h.Running = e.inner.IsRunning()
	h.Tasks = len(e.inner.List())
	h.Methods = len(e.inner.Methods().List())
	return h
}

func (e *engine) ListMethods() []MethodInfo {
	if e == nil || e.inner == nil {
		return nil
	}
	src := e.inner.Methods().List()
	out := make([]MethodInfo, 0, len(src))
	for _, m := range src {
		out = append(out, MethodInfo{Name: m.Name, Description: m.Description})
	}
	return out
}

func (e *engine) Stats() []TaskStatsView {
	if e == nil || e.inner == nil {
		return nil
	}
	src := e.inner.Stats()
	out := make([]TaskStatsView, 0, len(src))
	for _, s := range src {
		out = append(out, TaskStatsView{
			Name: s.Name, LastStart: s.LastStart, LastEnd: s.LastEnd, NextRun: s.NextRun,
			Success: s.Success, Failure: s.Failure, LastError: s.LastError, LastCost: s.LastCost,
		})
	}
	return out
}

func (e *engine) Underlying() *pkgtask.Scheduler {
	if e == nil {
		return nil
	}
	return e.inner
}
