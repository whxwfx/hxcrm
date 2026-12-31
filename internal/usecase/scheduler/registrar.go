package scheduler

import (
	"fmt"
	"strings"
	"sync"

	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

// MethodRegistrar 仅提供「方法注册」。
// 执行时机（cron）由前端 Web 写入 scheduled_tasks，经 TaskUseCase 挂到调度器。
type MethodRegistrar interface {
	RegisterMethod(name, description string, fn MethodFunc) error
	RegisterBuiltin(name, description string, fn MethodFunc) error
	ReserveBuiltin(name string)
}

type methodRegistrar struct {
	inner    *pkgtask.Scheduler
	builtins sync.Map
}

func newMethodRegistrar(inner *pkgtask.Scheduler) *methodRegistrar {
	return &methodRegistrar{inner: inner}
}

func (r *methodRegistrar) RegisterMethod(name, description string, fn MethodFunc) error {
	if r == nil || r.inner == nil {
		return fmt.Errorf("method registrar is nil")
	}
	if r.IsBuiltin(name) {
		return fmt.Errorf("reserved task method %q", name)
	}
	if fn == nil {
		return fmt.Errorf("method handler is nil")
	}
	return r.inner.Methods().Register(name, description, pkgtask.MethodHandler(fn))
}

// ReserveBuiltin 保留条件任务名，即使当前实例缺少对应依赖也不能被管理端占用。
func (r *methodRegistrar) ReserveBuiltin(name string) {
	r.builtins.Store(strings.TrimSpace(name), true)
}
func (r *methodRegistrar) IsBuiltin(name string) bool {
	_, ok := r.builtins.Load(strings.TrimSpace(name))
	return ok
}
func (r *methodRegistrar) RegisterBuiltin(name, description string, fn MethodFunc) error {
	r.ReserveBuiltin(name)
	return r.inner.Methods().Register(name, description, fn)
}
