package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

var ErrBuiltinLoad = errors.New("cannot load scheduled tasks or enabled builtin")

// Admin 管理可配置方法和 HTTP 任务。只有启动加载路径允许挂载内置任务。
type Admin struct {
	log    *zap.Logger
	mu     sync.Mutex
	engine Engine
	tasks  repo.ScheduledTaskRepo
}

// NewAdmin 构造任务管理实现（由 usecase.NewTask 直接返回）。
func NewAdmin(engine Engine, tasks repo.ScheduledTaskRepo) *Admin {
	return NewAdminWithLogger(engine, tasks, zap.L())
}
func NewAdminWithLogger(engine Engine, tasks repo.ScheduledTaskRepo, log *zap.Logger) *Admin {
	a := &Admin{engine: engine, tasks: tasks, log: log}
	if store, ok := tasks.(runCoordinator); ok && a.sch() != nil {
		a.sch().SetAdmission(a.admission(store))
	}
	return a
}

func (a *Admin) operation(ctx context.Context, op, name string, err error) {
	l := logger.FromContext(ctx, a.log).With(zap.String("operation", op), zap.String("task", name))
	if err != nil {
		l.Warn("task management failed", zap.String("error_type", fmt.Sprintf("%T", err)))
		return
	}
	l.Info("task management completed")
}

func (a *Admin) sch() *pkgtask.Scheduler {
	if a == nil || a.engine == nil {
		return nil
	}
	return a.engine.Underlying()
}

// Load 把数据库里已启用的任务挂到调度器。启动时调用；不写入新任务。
func (a *Admin) Load(ctx context.Context) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	rows, err := a.listRows(ctx)
	if err != nil {
		return 0, errors.Join(ErrBuiltinLoad, err)
	}
	var failed []error
	online := 0
	active := make(map[string]bool, len(rows))
	for i := range rows {
		row := &rows[i]
		if !row.Enabled {
			continue
		}
		builtin := a.engine.IsBuiltin(row.Name)
		// 条件任务可能由另一台具备对应依赖的实例创建。
		if builtin && !a.engine.Underlying().Methods().Has(row.Name) {
			continue
		}
		active[row.Name] = true
		if current, ok := a.sch().GetSpec(row.Name); ok && sameConfig(current, specFromRow(row)) {
			online++
			continue
		}
		job, ts, err := a.jobFromRow(row)
		if err == nil {
			err = a.mount(job, ts, true)
		}
		if err != nil {
			if builtin {
				err = errors.Join(ErrBuiltinLoad, err)
			}
			failed = append(failed, fmt.Errorf("task %s: %w", row.Name, err))
			continue
		}
		online++
	}
	for _, job := range a.sch().List() {
		if current, ok := a.sch().GetSpec(job.Name()); ok && current.Managed && !active[job.Name()] {
			if err := a.sch().Remove(job.Name()); err != nil {
				failed = append(failed, err)
			}
		}
	}
	logger.FromContext(ctx, a.log).Debug("task load finished", zap.Int("mounted", online), zap.Int("failed", len(failed)))
	return online, errors.Join(failed...)
}

func (a *Admin) listRows(ctx context.Context) ([]entity.ScheduledTask, error) {
	if a == nil || a.tasks == nil {
		return nil, ecode.E("Admin.listRows", ecode.ErrCodeFailedToListTasks, "repo unavailable", nil)
	}
	rows, err := a.tasks.List(ctx)
	if err != nil {
		return nil, ecode.WrapCode("Admin.listRows", ecode.ErrCodeFailedToListTasks, "", err)
	}
	return rows, nil
}

func (a *Admin) row(ctx context.Context, name string) (*entity.ScheduledTask, error) {
	row, err := a.tasks.Get(ctx, name)
	if err != nil {
		return nil, ecode.WrapCode("Admin.row", ecode.ErrCodeInternalError, "", err)
	}
	if row == nil || a.private(row) {
		return nil, ecode.WrapCode("Admin.row", ecode.ErrCodeTaskNotFound, "", fmt.Errorf("task %s not found", name))
	}
	return row, nil
}

// private 由程序注册信息决定，分组和数据库中的任务名不能赋予调用权限。
func (a *Admin) private(row *entity.ScheduledTask) bool {
	if a.engine == nil || a.engine.IsBuiltin(row.Name) {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(row.ExecutorType), pkgtask.ExecutorHTTP) {
		return false
	}
	cfg, err := pkgtask.ParseMethodConfig(json.RawMessage(row.ExecutorConfig))
	return err == nil && a.engine.IsBuiltin(cfg.MethodName)
}

var _ interface {
	Load(context.Context) (int, error)
	ListTasks(context.Context, *spec.ScheduledTaskQuery) (*spec.Result[*spec.ScheduledTaskView], error)
	GetTask(context.Context, string) (*spec.ScheduledTaskView, error)
	CreateTask(context.Context, *spec.ScheduledTaskCreateInput) (*spec.ScheduledTaskView, error)
	UpdateTask(context.Context, string, *spec.ScheduledTaskUpdateInput) (*spec.ScheduledTaskView, error)
	DeleteTask(context.Context, string) error
	SetTaskStatus(context.Context, string, bool) error
	TriggerTask(context.Context, string) (string, error)
	ListMethods(context.Context) ([]*spec.TaskMethodView, error)
} = (*Admin)(nil)

func sameConfig(a, b pkgtask.TaskOptions) bool {
	return a.Managed == b.Managed && a.Revision.Equal(b.Revision) && a.Schedule == b.Schedule && a.Description == b.Description && a.Group == b.Group && a.Retry == b.Retry && a.Timeout == b.Timeout && a.Policy == b.Policy && a.WithSeconds == b.WithSeconds && a.ExecutorType == b.ExecutorType && string(a.ExecutorConfig) == string(b.ExecutorConfig)
}
