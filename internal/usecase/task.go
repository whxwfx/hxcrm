package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/scheduler"
)

// TaskUseCase 管理公开方法与 HTTP 调度策略，不向协议层提供内置方法。
type TaskUseCase interface {
	ListTasks(ctx context.Context, query *spec.ScheduledTaskQuery) (*spec.Result[*spec.ScheduledTaskView], error)     // 列出任务
	GetTask(ctx context.Context, id string) (*spec.ScheduledTaskView, error)                                          // 获取任务
	CreateTask(ctx context.Context, input *spec.ScheduledTaskCreateInput) (*spec.ScheduledTaskView, error)            // 创建任务
	UpdateTask(ctx context.Context, id string, input *spec.ScheduledTaskUpdateInput) (*spec.ScheduledTaskView, error) // 更新任务
	DeleteTask(ctx context.Context, name string) error                                                                // 删除任务
	SetTaskStatus(ctx context.Context, id string, enabled bool) error                                                 // 设置任务状态
	TriggerTask(ctx context.Context, id string) (string, error)                                                       // 触发任务
	ListMethods(ctx context.Context) ([]*spec.TaskMethodView, error)                                                  // 列出方法
}

// NewTask 创建任务用例
func NewTask(engine scheduler.Engine, tasks repo.ScheduledTaskRepo, log *zap.Logger) (TaskUseCase, TaskLoader) {
	admin := scheduler.NewAdminWithLogger(engine, tasks, log.Named("tasks"))
	return admin, admin
}
