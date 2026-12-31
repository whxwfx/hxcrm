package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

func (a *Admin) CreateTask(ctx context.Context, input *spec.ScheduledTaskCreateInput) (view *spec.ScheduledTaskView, resultErr error) {
	defer func() {
		if input != nil {
			a.operation(ctx, "create", input.Name, resultErr)
		}
	}()
	a.mu.Lock()
	defer a.mu.Unlock()
	if input == nil || strings.TrimSpace(input.Name) == "" {
		return nil, ecode.E("Admin.CreateTask", ecode.ErrCodeInvalidRequest, "name required", nil)
	}
	if a.sch() == nil || a.tasks == nil {
		return nil, ecode.E("Admin.CreateTask", ecode.ErrCodeInternalError, "scheduler unavailable", nil)
	}
	if input.Name != strings.TrimSpace(input.Name) || a.engine.IsBuiltin(input.Name) || strings.ContainsAny(input.Name, "/\\") {
		return nil, ecode.E("Admin.CreateTask", ecode.ErrCodeInvalidRequest, "invalid task name", nil)
	}
	existing, err := a.tasks.Get(ctx, input.Name)
	if err != nil {
		return nil, ecode.WrapCode("Admin.CreateTask", ecode.ErrCodeFailedToCreateTask, "", err)
	}
	if existing != nil {
		return nil, ecode.WrapCode("Admin.CreateTask", ecode.ErrCodeTaskAlreadyExists, "", fmt.Errorf("task %s already exists", input.Name))
	}
	policy, err := parseExecutionPolicy(input.Policy)
	if err != nil {
		return nil, ecode.WrapCode("Admin.CreateTask", ecode.ErrCodeInvalidRequest, "", err)
	}
	sch := a.sch()
	job, ts, err := a.buildJob(sch, input.Name, input.Schedule, input.Description, input.WithSeconds, input.ExecutorType, input.ExecutorConfig)
	if err != nil {
		return nil, err
	}
	ts.Policy = policy
	if input.Group != "" {
		ts.Group = input.Group
	}
	if input.Retry != nil {
		ts.Retry = *input.Retry
	}
	if !validPolicy(ts.Policy, ts.Retry, input.TimeoutSec) {
		return nil, ecode.E("task policy", ecode.ErrCodeInvalidRequest, "invalid timeout or retry count", nil)
	}
	if input.TimeoutSec != nil {
		ts.Timeout = time.Duration(*input.TimeoutSec) * time.Second
	}
	enabled := input.Enabled == nil || *input.Enabled
	row := rowFromSpec(input.Name, ts, enabled)
	if err := a.tasks.Create(ctx, row); err != nil {
		return nil, ecode.WrapCode("Admin.CreateTask", ecode.ErrCodeFailedToCreateTask, "", err)
	}
	ts.Managed = true
	ts.Revision = row.UpdatedAt
	if err := a.mount(job, ts, enabled); err != nil {
		return nil, errors.Join(mapSchedulerErr(err, ecode.ErrCodeFailedToCreateTask), a.tasks.Delete(context.WithoutCancel(ctx), input.Name))
	}
	return a.GetTask(ctx, input.Name)
}

func (a *Admin) UpdateTask(ctx context.Context, id string, input *spec.ScheduledTaskUpdateInput) (view *spec.ScheduledTaskView, resultErr error) {
	defer func() { a.operation(ctx, "update", id, resultErr) }()
	a.mu.Lock()
	defer a.mu.Unlock()
	old, err := a.row(ctx, id)
	if err != nil {
		return nil, err
	}
	if input == nil {
		input = &spec.ScheduledTaskUpdateInput{}
	}
	schedule, description := old.Schedule, old.Description
	withSeconds := old.WithSeconds
	executorType := old.ExecutorType
	if input.Schedule != nil {
		schedule = strings.TrimSpace(*input.Schedule)
	}
	if input.Description != nil {
		description = *input.Description
	}
	if input.WithSeconds != nil {
		withSeconds = *input.WithSeconds
	}
	if input.ExecutorType != nil && strings.TrimSpace(*input.ExecutorType) != "" {
		executorType = *input.ExecutorType
	}
	config := json.RawMessage(old.ExecutorConfig)
	if len(input.ExecutorConfig) > 0 {
		merged, err := mergeExecutorConfig(old.ExecutorType, executorType, json.RawMessage(old.ExecutorConfig), input.ExecutorConfig)
		if err != nil {
			return nil, ecode.WrapCode("Admin.UpdateTask", ecode.ErrCodeTaskExecutorInvalid, "", err)
		}
		config = merged
	}
	sch := a.sch()
	job, ts, err := a.buildJob(sch, id, schedule, description, withSeconds, executorType, config)
	if err != nil {
		return nil, err
	}
	ts.Group = old.Group
	ts.Retry = old.Retry
	ts.Policy = pkgtask.ExecutionPolicy(old.Policy)
	if old.TimeoutSec > 0 {
		ts.Timeout = time.Duration(old.TimeoutSec) * time.Second
	}
	if input.Group != nil {
		ts.Group = *input.Group
	}
	if input.Retry != nil {
		ts.Retry = *input.Retry
	}
	if input.Policy != nil {
		policy, err := parseExecutionPolicy(*input.Policy)
		if err != nil {
			return nil, ecode.WrapCode("Admin.UpdateTask", ecode.ErrCodeInvalidRequest, "", err)
		}
		ts.Policy = policy
	}
	if !validPolicy(ts.Policy, ts.Retry, input.TimeoutSec) {
		return nil, ecode.E("task policy", ecode.ErrCodeInvalidRequest, "invalid timeout or retry count", nil)
	}
	if input.TimeoutSec != nil {
		ts.Timeout = time.Duration(*input.TimeoutSec) * time.Second
	}
	enabled := old.Enabled
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	row := rowFromSpec(id, ts, enabled)
	row.CreatedAt = old.CreatedAt
	row.UpdatedAt = old.UpdatedAt
	if err := a.tasks.Update(ctx, row); err != nil {
		return nil, ecode.WrapCode("Admin.UpdateTask", ecode.ErrCodeFailedToUpdateTask, "", err)
	}
	ts.Managed = true
	ts.Revision = row.UpdatedAt
	if err := a.mount(job, ts, enabled); err != nil {
		old.UpdatedAt = row.UpdatedAt
		return nil, errors.Join(mapSchedulerErr(err, ecode.ErrCodeFailedToUpdateTask), a.tasks.Update(context.WithoutCancel(ctx), old))
	}
	return a.GetTask(ctx, id)
}

func (a *Admin) DeleteTask(ctx context.Context, name string) (resultErr error) {
	defer func() { a.operation(ctx, "delete", name, resultErr) }()
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.row(ctx, name); err != nil {
		return err
	}
	if err := a.tasks.Delete(ctx, name); err != nil {
		return ecode.WrapCode("Admin.DeleteTask", ecode.ErrCodeFailedToDeleteTask, "", err)
	}
	sch := a.sch()
	if sch != nil {
		if _, ok := sch.Get(name); ok {
			if err := sch.Remove(name); err != nil {
				return mapSchedulerErr(err, ecode.ErrCodeFailedToDeleteTask)
			}
		}
	}
	return nil
}

func (a *Admin) SetTaskStatus(ctx context.Context, id string, enabled bool) error {
	_, err := a.UpdateTask(ctx, id, &spec.ScheduledTaskUpdateInput{Enabled: &enabled})
	return err
}

func (a *Admin) TriggerTask(ctx context.Context, id string) (executionID string, resultErr error) {
	defer func() { a.operation(logger.WithExecutionID(ctx, executionID), "trigger", id, resultErr) }()
	sch := a.sch()
	if sch == nil {
		return "", ecode.E("Admin.TriggerTask", ecode.ErrCodeFailedToTriggerTask, "scheduler unavailable", nil)
	}
	row, err := a.row(ctx, id)
	if err != nil {
		return "", err
	}
	if !row.Enabled {
		return "", ecode.E("Admin.TriggerTask", ecode.ErrCodeInvalidRequest, "task disabled", nil)
	}
	mounted, ok := sch.GetSpec(id)
	if !ok || a.private(rowFromSpec(id, mounted, true)) {
		return "", ecode.E("Admin.TriggerTask", ecode.ErrCodeTaskNotFound, "task unavailable", nil)
	}
	logID, err := sch.RunNowContext(ctx, id)
	if err != nil {
		return "", mapSchedulerErr(err, ecode.ErrCodeFailedToTriggerTask)
	}
	return logID, nil
}
