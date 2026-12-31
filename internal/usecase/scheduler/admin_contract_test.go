package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	pkgtask "github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

func TestMapSchedulerErrUsesSentinels(t *testing.T) {
	schedule := fmt.Errorf("%w already exists not found invalid schedule: %s", pkgtask.ErrSchedule, "0 0 * * *")
	mapped := mapSchedulerErr(schedule, ecode.ErrCodeFailedToCreateTask)
	if ecode.CodeOf(mapped) != ecode.ErrCodeTaskScheduleInvalid || !errors.Is(mapped, pkgtask.ErrSchedule) {
		t.Fatalf("schedule sentinel lost, code %d", ecode.CodeOf(mapped))
	}
	missing := mapSchedulerErr(fmt.Errorf("already exists but %w: task", pkgtask.ErrTaskNotFound), ecode.ErrCodeFailedToDeleteTask)
	if ecode.CodeOf(missing) != ecode.ErrCodeTaskNotFound {
		t.Fatalf("not found code %d", ecode.CodeOf(missing))
	}
	exists := mapSchedulerErr(fmt.Errorf("%w: task", pkgtask.ErrTaskExists), ecode.ErrCodeFailedToUpdateTask)
	if ecode.CodeOf(exists) != ecode.ErrCodeTaskAlreadyExists {
		t.Fatalf("exists code %d", ecode.CodeOf(exists))
	}
	unknown := mapSchedulerErr(errors.New("already exists not found invalid schedule"), ecode.ErrCodeFailedToTriggerTask)
	if ecode.CodeOf(unknown) != ecode.ErrCodeFailedToTriggerTask {
		t.Fatalf("plain text must not classify, code %d", ecode.CodeOf(unknown))
	}
	if ecode.StatusOf(ecode.ErrCodePrecondition) != 412 {
		t.Fatalf("precondition status changed")
	}
}

type memTasks struct {
	rows map[string]*entity.ScheduledTask
}

func (m *memTasks) List(context.Context) ([]entity.ScheduledTask, error) {
	out := make([]entity.ScheduledTask, 0, len(m.rows))
	for _, row := range m.rows {
		out = append(out, *row)
	}
	return out, nil
}

func (m *memTasks) Get(_ context.Context, name string) (*entity.ScheduledTask, error) {
	row := m.rows[name]
	if row == nil {
		return nil, nil
	}
	copy := *row
	return &copy, nil
}

func (m *memTasks) Create(_ context.Context, row *entity.ScheduledTask) error {
	if m.rows == nil {
		m.rows = map[string]*entity.ScheduledTask{}
	}
	copy := *row
	m.rows[row.Name] = &copy
	return nil
}

func (m *memTasks) Update(_ context.Context, row *entity.ScheduledTask) error {
	copy := *row
	m.rows[row.Name] = &copy
	return nil
}

func (m *memTasks) Delete(_ context.Context, name string) error {
	delete(m.rows, name)
	return nil
}

func TestTaskUpdateKeepsOmittedFieldsAndRedactsView(t *testing.T) {
	ctx := context.Background()
	eng := New(ctx)
	admin := NewAdmin(eng, &memTasks{})
	retry, timeout := 2, 30
	raw := json.RawMessage(`{"url":"https://example.test/hook","method":"POST","headers":{"Authorization":"secret","X-Trace":"1"},"body":"token=1"}`)
	view, err := admin.CreateTask(ctx, &spec.ScheduledTaskCreateInput{
		Name: "hook", Schedule: "0 * * * *", Description: "first", ExecutorType: pkgtask.ExecutorHTTP,
		ExecutorConfig: raw, Policy: "skip", Retry: &retry, TimeoutSec: &timeout,
	})
	if err != nil {
		t.Fatal(err)
	}
	stored, err := admin.tasks.Get(ctx, "hook")
	if err != nil || stored == nil {
		t.Fatal(err)
	}
	if stored.Policy != int(pkgtask.SkipIfRunning) || stored.Retry != 2 || stored.TimeoutSec != 30 || stored.WithSeconds {
		t.Fatalf("stored policy=%d retry=%d timeout=%d seconds=%v", stored.Policy, stored.Retry, stored.TimeoutSec, stored.WithSeconds)
	}
	if !json.Valid(view.ExecutorConfig) || strings.Contains(string(view.ExecutorConfig), "secret") || strings.Contains(string(view.ExecutorConfig), "token=1") {
		t.Fatalf("view leaked config %s", view.ExecutorConfig)
	}
	if !strings.Contains(string(view.ExecutorConfig), "X-Trace") {
		t.Fatalf("ordinary header was removed: %s", view.ExecutorConfig)
	}

	desc := "second"
	if _, err := admin.UpdateTask(ctx, "hook", &spec.ScheduledTaskUpdateInput{Description: &desc}); err != nil {
		t.Fatal(err)
	}
	stored, _ = admin.tasks.Get(ctx, "hook")
	if stored.Description != "second" || stored.WithSeconds || stored.Schedule != "0 * * * *" {
		t.Fatalf("omitted update changed schedule %+v", stored)
	}
	if !strings.Contains(stored.ExecutorConfig, "secret") || !strings.Contains(stored.ExecutorConfig, "token=1") {
		t.Fatalf("omitted config was dropped: %s", stored.ExecutorConfig)
	}

	seconds := false
	schedule := "0 * * * *"
	withTrue := true
	six := "0 * * * * *"
	if _, err := admin.UpdateTask(ctx, "hook", &spec.ScheduledTaskUpdateInput{WithSeconds: &withTrue, Schedule: &six}); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.UpdateTask(ctx, "hook", &spec.ScheduledTaskUpdateInput{WithSeconds: &seconds, Schedule: &schedule}); err != nil {
		t.Fatal(err)
	}
	stored, _ = admin.tasks.Get(ctx, "hook")
	if stored.WithSeconds {
		t.Fatal("explicit false was stored as true")
	}
	trimmed := json.RawMessage(`{"url":"https://example.test/hook","method":"POST"}`)
	if _, err := admin.UpdateTask(ctx, "hook", &spec.ScheduledTaskUpdateInput{ExecutorConfig: trimmed}); err != nil {
		t.Fatal(err)
	}
	stored, _ = admin.tasks.Get(ctx, "hook")
	if !strings.Contains(stored.ExecutorConfig, "secret") || !strings.Contains(stored.ExecutorConfig, "token=1") {
		t.Fatalf("omitted secret was not kept: %s", stored.ExecutorConfig)
	}
	again, err := admin.GetTask(ctx, "hook")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(again.ExecutorConfig), "secret") || strings.Contains(string(again.ExecutorConfig), "token=1") {
		t.Fatalf("read still exposes secrets: %s", again.ExecutorConfig)
	}
}

func TestBuiltinOnlyRunsThroughInternalSchedule(t *testing.T) {
	ctx := t.Context()
	eng := New(ctx)
	calls := 0
	if err := eng.RegisterBuiltin("private", "", func(context.Context, map[string]any) error { calls++; return nil }); err != nil {
		t.Fatal(err)
	}
	eng.ReserveBuiltin("conditional")
	store := &memTasks{rows: map[string]*entity.ScheduledTask{}}
	admin := NewAdmin(eng, store)
	const raw = `{"method_name":"private"}`
	for _, name := range []string{"private", "alias", "conditional"} {
		if _, err := admin.CreateTask(ctx, &spec.ScheduledTaskCreateInput{Name: name, Schedule: "* * * * *", ExecutorConfig: json.RawMessage(raw)}); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	for _, name := range []string{"private", "alias"} {
		store.rows[name] = &entity.ScheduledTask{Name: name, ExecutorType: "method", Schedule: "* * * * *", ExecutorConfig: raw, Enabled: true}
	}
	if n, err := admin.Load(ctx); n != 1 || err == nil {
		t.Fatalf("expected alias rejection: %d %v", n, err)
	}
	if _, ok := eng.Underlying().Get("alias"); ok {
		t.Fatal("loaded alias")
	}
	if methods, err := admin.ListMethods(ctx); err != nil || len(methods) != 0 {
		t.Fatal(methods, err)
	}
	if rows, err := admin.ListTasks(ctx, nil); err != nil || rows.Total != 0 {
		t.Fatal(rows, err)
	}
	for _, name := range []string{"private", "alias"} {
		if _, err := admin.GetTask(ctx, name); err == nil {
			t.Fatal("read private")
		}
		if _, err := admin.TriggerTask(ctx, name); err == nil {
			t.Fatal("triggered private")
		}
		if _, err := admin.UpdateTask(ctx, name, nil); err == nil {
			t.Fatal("updated private")
		}
		if admin.SetTaskStatus(ctx, name, false) == nil || admin.DeleteTask(ctx, name) == nil {
			t.Fatal("mutated private")
		}
	}
	if calls != 0 {
		t.Fatal("external invocation")
	}
	if _, err := eng.Trigger(ctx, "private"); err != nil || calls != 1 {
		t.Fatal("internal invocation", err)
	}
}

func TestReloadAndValidatePolicy(t *testing.T) {
	ctx := t.Context()
	store := &memTasks{}
	setup := func() *Admin {
		eng := New(ctx)
		if err := eng.RegisterMethod("public", "", func(context.Context, map[string]any) error { return nil }); err != nil {
			t.Fatal(err)
		}
		if err := eng.RegisterBuiltin("hidden", "", func(context.Context, map[string]any) error { return nil }); err != nil {
			t.Fatal(err)
		}
		return NewAdmin(eng, store)
	}
	a := setup()
	disabled := false
	retry, timeout := 2, 35
	_, err := a.CreateTask(ctx, &spec.ScheduledTaskCreateInput{Name: "public", Schedule: "* * * * *", Enabled: &disabled, Policy: "forbid", Retry: &retry, TimeoutSec: &timeout})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.TriggerTask(ctx, "public"); err == nil {
		t.Fatal("triggered disabled task")
	}
	if err := a.SetTaskStatus(ctx, "public", true); err != nil {
		t.Fatal(err)
	}
	bad := "bad"
	for _, in := range []*spec.ScheduledTaskUpdateInput{{Schedule: &bad}, {ExecutorConfig: json.RawMessage(`{"method_name":"hidden"}`)}, {ExecutorConfig: json.RawMessage(`{}`)}} {
		if _, err := a.UpdateTask(ctx, "public", in); err == nil {
			t.Fatal("accepted invalid update")
		}
	}
	b := setup()
	if n, err := b.Load(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	got, err := b.GetTask(ctx, "public")
	if err != nil || got.Policy != "forbid" || got.TimeoutSec != 35 || got.Retry != 2 || !got.Enabled {
		t.Fatal(got, err)
	}
	for _, raw := range []string{`{"url":"http://localhost"}`, `{"url":"https://example.org","allow_private_network":true}`, `{"url":"file:///test"}`} {
		if _, err := a.CreateTask(ctx, &spec.ScheduledTaskCreateInput{Name: "url", Schedule: "* * * * *", ExecutorType: "http", ExecutorConfig: json.RawMessage(raw)}); err == nil {
			t.Fatal("accepted invalid HTTP target")
		}
	}
}

func TestHTTPSecretViewRoundTrip(t *testing.T) {
	stored := json.RawMessage(`{"url":"https://example.test/hook?sign=secret","headers":{"X-Custom":"secret"},"body":"secret"}`)
	view := redactExecutorConfig("http", stored)
	if len(view) == 0 || strings.Contains(string(view), "secret") {
		t.Fatalf("unexpected redaction %s", view)
	}
	merged, err := mergeExecutorConfig("http", "http", stored, view)
	if err != nil || strings.Count(string(merged), "secret") != 3 {
		t.Fatalf("lost hidden values: %v", err)
	}
	other := json.RawMessage(strings.Replace(string(view), "example.test", "example.org", 1))
	merged, err = mergeExecutorConfig("http", "http", stored, other)
	if err != nil || strings.Contains(string(merged), "secret") {
		t.Fatal("credentials moved across targets")
	}
	pathStored := json.RawMessage(`{"url":"https://example.test/hooks/abcdefghijklmnopqrstuvwxyz1234"}`)
	pathView := redactExecutorConfig("http", pathStored)
	if strings.Contains(string(pathView), "abcdefghijklmnopqrstuvwxyz1234") || !strings.Contains(string(pathView), hiddenQuery) {
		t.Fatalf("path token leaked: %s", pathView)
	}
	pathMerged, err := mergeExecutorConfig("http", "http", pathStored, pathView)
	if err != nil || !strings.Contains(string(pathMerged), "abcdefghijklmnopqrstuvwxyz1234") {
		t.Fatalf("lost path token: %v %s", err, pathMerged)
	}
}

func TestLoadRejectsBrokenBuiltinAndSkipsUnavailableConditional(t *testing.T) {
	eng := New(t.Context())
	eng.ReserveBuiltin("optional")
	if err := eng.RegisterBuiltin("required", "", func(context.Context, map[string]any) error { return nil }); err != nil {
		t.Fatal(err)
	}
	rows := &memTasks{rows: map[string]*entity.ScheduledTask{
		"optional": {Name: "optional", Enabled: true},
		"required": {Name: "required", Enabled: true, ExecutorType: "method", Schedule: "bad"},
	}}
	admin := NewAdmin(eng, rows)
	if _, err := admin.Load(t.Context()); !errors.Is(err, ErrBuiltinLoad) {
		t.Fatal(err)
	}
	rows.rows["required"].Enabled = false
	if n, err := admin.Load(t.Context()); n != 0 || err != nil {
		t.Fatal(n, err)
	}
}

func (m *memTasks) CreateIfAbsent(ctx context.Context, row *entity.ScheduledTask) (bool, error) {
	if m.rows[row.Name] != nil {
		return false, nil
	}
	return true, m.Create(ctx, row)
}

func (m *memTasks) EncryptLegacy(context.Context) (int, error) { return 0, nil }
