package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

func (a *Admin) jobFromRow(row *entity.ScheduledTask) (pkgtask.Task, pkgtask.TaskOptions, error) {
	job, ts, err := a.buildJob(a.sch(), row.Name, row.Schedule, row.Description, row.WithSeconds, row.ExecutorType, json.RawMessage(row.ExecutorConfig))
	if err != nil {
		return nil, pkgtask.TaskOptions{}, err
	}
	if row.Group != "" {
		ts.Group = row.Group
	}
	ts.Retry = row.Retry
	ts.Managed = true
	ts.Revision = row.UpdatedAt
	ts.Policy = pkgtask.ExecutionPolicy(row.Policy)
	timeout := &row.TimeoutSec
	if row.TimeoutSec == 0 {
		timeout = nil
	}
	if !validPolicy(ts.Policy, ts.Retry, timeout) {
		return nil, pkgtask.TaskOptions{}, ecode.E("Admin.jobFromRow", ecode.ErrCodeInvalidRequest, "invalid policy", nil)
	}
	if row.TimeoutSec > 0 {
		ts.Timeout = time.Duration(row.TimeoutSec) * time.Second
	}
	return job, ts, nil
}

func (a *Admin) buildJob(sch *pkgtask.Scheduler, name, schedule, description string, withSeconds bool, executorType string, executorConfig json.RawMessage) (pkgtask.Task, pkgtask.TaskOptions, error) {
	if sch == nil {
		return nil, pkgtask.TaskOptions{}, ecode.E("Admin.buildJob", ecode.ErrCodeInternalError, "scheduler unavailable", nil)
	}
	executorType = strings.ToLower(strings.TrimSpace(executorType))
	if executorType == "" {
		executorType = pkgtask.ExecutorMethod
	}
	if err := pkgtask.ValidateSchedule(strings.TrimSpace(schedule)); err != nil {
		return nil, pkgtask.TaskOptions{}, ecode.WrapCode("Admin.buildJob", ecode.ErrCodeTaskScheduleInvalid, "", err)
	}
	if a.engine.IsBuiltin(name) && executorType != pkgtask.ExecutorMethod {
		return nil, pkgtask.TaskOptions{}, invalidExecutor()
	}
	ts := pkgtask.DefaultTaskOptions(strings.TrimSpace(schedule))
	ts.Description = strings.TrimSpace(description)
	ts.Group = pkgtask.GroupAdmin
	ts.WithSeconds = withSeconds
	ts.ExecutorType = executorType
	ts.ExecutorConfig = append(json.RawMessage(nil), executorConfig...)

	switch executorType {
	case pkgtask.ExecutorMethod:
		cfg, err := pkgtask.ParseMethodConfig(executorConfig)
		if err != nil && len(executorConfig) > 0 {
			return nil, pkgtask.TaskOptions{}, invalidExecutor()
		}
		if err != nil {
			cfg = &pkgtask.MethodConfig{MethodName: name}
			raw, _ := json.Marshal(cfg)
			ts.ExecutorConfig = raw
		}
		if (a.engine.IsBuiltin(cfg.MethodName) || a.engine.IsBuiltin(name)) && (name != cfg.MethodName || len(cfg.Params) > 0) {
			return nil, pkgtask.TaskOptions{}, invalidExecutor()
		}
		if !sch.Methods().Has(cfg.MethodName) {
			return nil, pkgtask.TaskOptions{}, ecode.WrapCode("Admin.buildJob", ecode.ErrCodeTaskExecutorInvalid, "", fmt.Errorf("method %s not registered", cfg.MethodName))
		}
		// 参数由每次执行单独持有，避免重叠执行共享可变 map。
		raw := ts.ExecutorConfig
		return pkgtask.NewFuncTask(name, func(ctx context.Context) error {
			call, err := pkgtask.ParseMethodConfig(raw)
			if err != nil {
				return err
			}
			return sch.Methods().Call(ctx, call.MethodName, call.Params)
		}), ts, nil
	case pkgtask.ExecutorHTTP:
		cfg, err := pkgtask.ParseHTTPConfig(executorConfig)
		if err != nil {
			return nil, pkgtask.TaskOptions{}, ecode.WrapCode("Admin.buildJob", ecode.ErrCodeTaskExecutorInvalid, "", err)
		}
		if cfg.AllowPrivateNetwork || pkgtask.ValidateHTTP(cfg) != nil {
			return nil, pkgtask.TaskOptions{}, invalidExecutor()
		}
		return pkgtask.NewFuncTask(name, func(ctx context.Context) error {
			return pkgtask.RunHTTP(ctx, cfg)
		}), ts, nil
	default:
		return nil, pkgtask.TaskOptions{}, ecode.WrapCode("Admin.buildJob", ecode.ErrCodeTaskExecutorInvalid, "", fmt.Errorf("unsupported executor_type %s", executorType))
	}
}

func (a *Admin) mount(job pkgtask.Task, ts pkgtask.TaskOptions, enabled bool) error {
	sch := a.sch()
	if sch == nil {
		return fmt.Errorf("scheduler unavailable")
	}
	name := job.Name()
	if !enabled {
		if _, ok := sch.Get(name); ok {
			return sch.Remove(name)
		}
		return nil
	}
	if _, ok := sch.Get(name); ok {
		if err := sch.Update(job, ts); err != nil {
			return err
		}
	} else if err := sch.Add(job, ts); err != nil {
		return err
	}
	return sch.SetEnabled(name, true)
}

func rowFromSpec(name string, ts pkgtask.TaskOptions, enabled bool) *entity.ScheduledTask {
	timeout := int(ts.Timeout / time.Second)
	if timeout < 0 {
		timeout = 0
	}
	executorType := ts.ExecutorType
	if executorType == "" {
		executorType = pkgtask.ExecutorMethod
	}
	return &entity.ScheduledTask{
		Name:           name,
		Description:    ts.Description,
		Schedule:       ts.Schedule,
		WithSeconds:    ts.WithSeconds,
		ExecutorType:   executorType,
		ExecutorConfig: string(ts.ExecutorConfig),
		Group:          ts.Group,
		Retry:          ts.Retry,
		TimeoutSec:     timeout,
		Policy:         int(ts.Policy),
		Enabled:        enabled,
	}
}

func specFromRow(row *entity.ScheduledTask) pkgtask.TaskOptions {
	ts := pkgtask.DefaultTaskOptions(row.Schedule)
	ts.Description = row.Description
	ts.WithSeconds = row.WithSeconds
	ts.ExecutorType = row.ExecutorType
	ts.ExecutorConfig = json.RawMessage(row.ExecutorConfig)
	ts.Group = row.Group
	ts.Retry = row.Retry
	ts.Managed = true
	ts.Revision = row.UpdatedAt
	ts.Policy = pkgtask.ExecutionPolicy(row.Policy)
	if row.TimeoutSec > 0 {
		ts.Timeout = time.Duration(row.TimeoutSec) * time.Second
	}
	return ts
}

func invalidExecutor() error {
	return ecode.E("Admin.buildJob", ecode.ErrCodeTaskExecutorInvalid, "invalid executor", nil)
}
func validPolicy(policy pkgtask.ExecutionPolicy, retry int, timeout *int) bool {
	return policy >= pkgtask.AllowConcurrent && policy <= pkgtask.SkipIfRunning && retry >= 0 && retry <= 10 && (timeout == nil || (*timeout >= 1 && *timeout <= 86400))
}
func policyName(p pkgtask.ExecutionPolicy) string {
	switch p {
	case pkgtask.AllowConcurrent:
		return "allow"
	case pkgtask.ForbidConcurrent:
		return "forbid"
	case pkgtask.SkipIfRunning:
		return "skip"
	}
	return "unknown"
}
func parseExecutionPolicy(raw string) (pkgtask.ExecutionPolicy, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return pkgtask.SkipIfRunning, nil
	case "allow", "allow_concurrent":
		return pkgtask.AllowConcurrent, nil
	case "forbid", "forbid_concurrent":
		return pkgtask.ForbidConcurrent, nil
	case "skip", "skip_if_running":
		return pkgtask.SkipIfRunning, nil
	default:
		return 0, fmt.Errorf("unknown execution policy %q", raw)
	}
}
