package scheduler

import (
	"context"
	"strings"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

func (a *Admin) ListTasks(ctx context.Context, query *spec.ScheduledTaskQuery) (*spec.Result[*spec.ScheduledTaskView], error) {
	rows, err := a.listRows(ctx)
	if err != nil {
		return nil, err
	}
	if query == nil {
		query = &spec.ScheduledTaskQuery{}
	}
	sch := a.sch()
	statsByName := map[string]pkgtask.TaskStatsView{}
	if sch != nil {
		for _, s := range sch.Stats() {
			statsByName[s.Name] = s
		}
	}
	all := make([]*spec.ScheduledTaskView, 0, len(rows))
	for i := range rows {
		if a.private(&rows[i]) {
			continue
		}
		view := a.viewRow(sch, &rows[i], statsByName[rows[i].Name])
		if q := strings.TrimSpace(query.TaskName); q != "" && !strings.Contains(strings.ToLower(view.Name), strings.ToLower(q)) {
			continue
		}
		if et := strings.TrimSpace(query.ExecutorType); et != "" && !strings.EqualFold(view.ExecutorType, et) {
			continue
		}
		if query.Enabled != nil && view.Enabled != *query.Enabled {
			continue
		}
		all = append(all, view)
	}
	page, size := query.Page, query.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	total := int64(len(all))
	start := (page - 1) * size
	var pageItems []*spec.ScheduledTaskView
	if start < len(all) {
		end := min(start+size, len(all))
		pageItems = all[start:end]
	}
	list := spec.NewListResult(pageItems, total)
	return &spec.Result[*spec.ScheduledTaskView]{
		ListResult: &list,
		Page:       page,
		PageSize:   size,
		IsHasMore:  total > int64(page*size),
		IsHasPrev:  page > 1,
	}, nil
}

func (a *Admin) GetTask(ctx context.Context, id string) (*spec.ScheduledTaskView, error) {
	row, err := a.row(ctx, id)
	if err != nil {
		return nil, err
	}
	sch := a.sch()
	statsByName := map[string]pkgtask.TaskStatsView{}
	if sch != nil {
		for _, s := range sch.Stats() {
			statsByName[s.Name] = s
		}
	}
	return a.viewRow(sch, row, statsByName[row.Name]), nil
}

func (a *Admin) ListMethods(_ context.Context) ([]*spec.TaskMethodView, error) {
	if a == nil || a.engine == nil {
		return nil, nil
	}
	methods := a.engine.ListMethods()
	out := make([]*spec.TaskMethodView, 0, len(methods))
	for _, m := range methods {
		if a.engine.IsBuiltin(m.Name) {
			continue
		}
		out = append(out, &spec.TaskMethodView{Name: m.Name, Description: m.Description})
	}
	return out, nil
}

func (a *Admin) viewRow(sch *pkgtask.Scheduler, row *entity.ScheduledTask, stats pkgtask.TaskStatsView) *spec.ScheduledTaskView {
	view := toView(sch, row.Name, specFromRow(row), stats)
	if sch == nil || !hasTask(sch, row.Name) {
		if row.Enabled {
			view.Status = "exception"
			view.LastError = "task not mounted"
		}
		view.Enabled = row.Enabled
		if !row.Enabled {
			view.Status = "pause"
		}
	}
	return view
}

func hasTask(sch *pkgtask.Scheduler, name string) bool {
	_, ok := sch.Get(name)
	return ok
}

func toView(sch *pkgtask.Scheduler, name string, ts pkgtask.TaskOptions, stats pkgtask.TaskStatsView) *spec.ScheduledTaskView {
	enabled := true
	status := taskStatus(stats)
	if sch != nil {
		if e, err := sch.IsEnabled(name); err == nil {
			enabled = e
			if !enabled {
				status = "pause"
			}
		}
	}
	executorType := ts.ExecutorType
	if executorType == "" {
		executorType = pkgtask.ExecutorMethod
	}
	if executorType == pkgtask.ExecutorHTTP && stats.LastError != "" {
		stats.LastError = "HTTP task failed"
	}
	return &spec.ScheduledTaskView{
		ID:             name,
		Name:           name,
		Description:    ts.Description,
		Schedule:       ts.Schedule,
		WithSeconds:    ts.WithSeconds,
		ExecutorType:   executorType,
		ExecutorConfig: redactExecutorConfig(executorType, ts.ExecutorConfig),
		Group:          ts.Group,
		Policy:         policyName(ts.Policy),
		Retry:          ts.Retry,
		TimeoutSec:     int(ts.Timeout / time.Second),
		Enabled:        enabled,
		LastStart:      stats.LastStart,
		LastEnd:        stats.LastEnd,
		NextRun:        stats.NextRun,
		Success:        stats.Success,
		Failure:        stats.Failure,
		LastError:      stats.LastError,
		LastCost:       stats.LastCost,
		Status:         status,
		Percent:        taskPercent(stats.Success, stats.Failure),
	}
}

func taskStatus(stats pkgtask.TaskStatsView) string {
	if stats.LastError != "" {
		return "exception"
	}
	if !stats.LastStart.IsZero() && (stats.LastEnd.IsZero() || stats.LastStart.After(stats.LastEnd)) {
		return "active"
	}
	if stats.LastStart.IsZero() {
		return "normal"
	}
	return "success"
}

func taskPercent(success, failure int64) int {
	total := success + failure
	if total <= 0 {
		return 0
	}
	return int(success * 100 / total)
}
