package usecase

import (
	"context"

	"github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

// TaskProvider 由用例实现。装配时取得函数，调度时才执行业务。
type TaskProvider interface {
	Task() task.MethodHandler
}

// TaskLoader 只在启动时加载任务。
type TaskLoader interface {
	Load(context.Context) (int, error)
}
