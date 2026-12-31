package scheduler

import (
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

// MethodFunc 领域服务注册到调度器的可调用方法。
type MethodFunc = task.MethodHandler

// Health 调度器健康视图。
type Health struct {
	Running bool
	Tasks   int
	Methods int
}

// MethodInfo 已注册方法描述（供前端下拉选择执行目标）。
type MethodInfo struct {
	Name        string
	Description string
}

// TaskStatsView 任务运行统计。
type TaskStatsView struct {
	Name      string
	LastStart time.Time
	LastEnd   time.Time
	NextRun   time.Time
	Success   int64
	Failure   int64
	LastError string
	LastCost  time.Duration
}
