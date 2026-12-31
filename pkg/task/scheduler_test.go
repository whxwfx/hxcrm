package task

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

type MockTask struct {
	name        string
	executeFunc func(ctx context.Context) error
}

func (m *MockTask) Execute(ctx context.Context) error {
	if m.executeFunc != nil {
		return m.executeFunc(ctx)
	}
	return nil
}

func (m *MockTask) Name() string { return m.name }

func TestSchedulerShutdown(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	if err := scheduler.Add(&MockTask{name: "shutdown-test"}, TaskOptions{
		Schedule: "*/1 * * * * *",
		Timeout:  5 * time.Second,
		Policy:   AllowConcurrent,
	}); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := scheduler.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown should succeed, got error: %v", err)
	}
	if scheduler.IsRunning() {
		t.Error("Scheduler should not be running after Shutdown")
	}
}

func TestSchedulerStats(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	defer scheduler.Stop()
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	if err := scheduler.Add(&MockTask{name: "stats-test"}, TaskOptions{
		Schedule: "*/1 * * * * *",
		Timeout:  5 * time.Second,
		Policy:   AllowConcurrent,
	}); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	time.Sleep(2 * time.Second)
	stats := scheduler.Stats()
	if len(stats) == 0 {
		t.Fatal("Stats should return at least one task")
	}
	found := false
	for _, stat := range stats {
		if stat.Name == "stats-test" {
			found = true
			if stat.Success == 0 && stat.Failure == 0 {
				t.Error("Task should have been executed at least once")
			}
		}
	}
	if !found {
		t.Error("Should find stats-test task in stats")
	}
}

func TestSchedulerBasicOperations(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	defer scheduler.Stop()
	if scheduler.IsRunning() {
		t.Error("Scheduler should not be running initially")
	}
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	if !scheduler.IsRunning() {
		t.Error("Scheduler should be running after Start")
	}
	spec := TaskOptions{
		Schedule:    "*/1 * * * * *",
		Description: "Test task",
		Retry:       2,
		Timeout:     30 * time.Second,
		Policy:      AllowConcurrent,
		Group:       GroupSystem,
	}
	if err := scheduler.Add(&MockTask{name: "test-task"}, spec); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	job, ok := scheduler.Get("test-task")
	if !ok || job.Name() != "test-task" {
		t.Fatal("Task should exist after adding")
	}
	got, ok := scheduler.GetSpec("test-task")
	if !ok || got.Schedule != spec.Schedule || got.Group != GroupSystem {
		t.Fatalf("unexpected spec: %+v", got)
	}
	if len(scheduler.List()) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(scheduler.List()))
	}
	nextRun, err := scheduler.NextRun("test-task")
	if err != nil || nextRun.IsZero() {
		t.Fatalf("next run: %v %v", nextRun, err)
	}
	if err := scheduler.Remove("test-task"); err != nil {
		t.Fatalf("Failed to remove task: %v", err)
	}
	if len(scheduler.List()) != 0 {
		t.Fatalf("Expected 0 tasks after removal, got %d", len(scheduler.List()))
	}
}

func TestSchedulerTaskExecution(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	defer scheduler.Stop()
	var executed atomic.Bool
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	if err := scheduler.Add(&MockTask{
		name: "execution-test",
		executeFunc: func(ctx context.Context) error {
			executed.Store(true)
			return nil
		},
	}, TaskOptions{
		Schedule: "*/1 * * * * *",
		Timeout:  5 * time.Second,
		Policy:   AllowConcurrent,
	}); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	time.Sleep(2 * time.Second)
	if !executed.Load() {
		t.Fatal("Task should have been executed")
	}
	stats := scheduler.GetTaskStats()["execution-test"]
	if stats.Success == 0 {
		t.Fatal("Task should have been executed successfully at least once")
	}
}

func TestSchedulerExecutionPolicy(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	defer scheduler.Stop()
	var executionCount atomic.Int32
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	if err := scheduler.Add(&MockTask{
		name: "policy-test",
		executeFunc: func(ctx context.Context) error {
			executionCount.Add(1)
			time.Sleep(500 * time.Millisecond)
			return nil
		},
	}, TaskOptions{
		Schedule: "*/1 * * * * *",
		Timeout:  5 * time.Second,
		Policy:   SkipIfRunning,
	}); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	time.Sleep(3 * time.Second)
	if executionCount.Load() == 0 {
		t.Fatal("Task should have been executed at least once")
	}
}

func TestSchedulerUpdateTask(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	defer scheduler.Stop()
	job := &MockTask{name: "update-test"}
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	if err := scheduler.Add(job, TaskOptions{
		Schedule:    "0 * * * * *",
		Description: "Original description",
		Retry:       1,
		Timeout:     10 * time.Second,
		Policy:      AllowConcurrent,
		Group:       GroupAdmin,
	}); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}
	updated := TaskOptions{
		Schedule:    "0 */2 * * * *",
		Description: "Updated description",
		Retry:       2,
		Timeout:     20 * time.Second,
		Policy:      ForbidConcurrent,
		Group:       GroupAdmin,
	}
	if err := scheduler.Update(job, updated); err != nil {
		t.Fatalf("Failed to update task: %v", err)
	}
	got, ok := scheduler.GetSpec("update-test")
	if !ok {
		t.Fatal("Task spec should exist after update")
	}
	if got.Schedule != updated.Schedule || got.Description != updated.Description ||
		got.Retry != updated.Retry || got.Policy != updated.Policy {
		t.Fatalf("unexpected updated spec: %+v", got)
	}
}

func TestSchedulerPauseResume(t *testing.T) {
	scheduler := NewScheduler(context.Background())
	defer scheduler.Stop()
	if err := scheduler.Start(); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.Add(NewFuncTask("pause-test", func(context.Context) error { return nil }), TaskOptions{
		Schedule: "*/1 * * * * *",
		Group:    GroupAdmin,
		Timeout:  time.Second,
	}); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.SetEnabled("pause-test", false); err != nil {
		t.Fatal(err)
	}
	enabled, err := scheduler.IsEnabled("pause-test")
	if err != nil || enabled {
		t.Fatalf("expected paused, enabled=%v err=%v", enabled, err)
	}
	if err := scheduler.SetEnabled("pause-test", true); err != nil {
		t.Fatal(err)
	}
	enabled, err = scheduler.IsEnabled("pause-test")
	if err != nil || !enabled {
		t.Fatalf("expected resumed, enabled=%v err=%v", enabled, err)
	}
}

func TestCronSuccessOmitsInfoLogs(t *testing.T) {
	core, recorded := observer.New(zapcore.InfoLevel)
	s := NewSchedulerWithLogger(t.Context(), zap.New(core))
	task := &MockTask{name: "quiet", executeFunc: func(context.Context) error { return nil }}
	if err := s.Add(task, TaskOptions{Schedule: "0 0 1 1 *", Timeout: time.Second}); err != nil {
		t.Fatal(err)
	}
	s.mu.RLock()
	entry := s.entries[task.Name()]
	s.mu.RUnlock()
	if id := s.executeTask(context.Background(), entry, "cron"); id == "" {
		t.Fatal("cron run missing")
	}
	for _, item := range recorded.All() {
		if item.Message == "task started" || item.Message == "task completed" || item.Message == "task already running" {
			t.Fatalf("cron success logged at info: %s", item.Message)
		}
	}

	task.executeFunc = func(context.Context) error { return errors.New("boom") }
	if id := s.executeTask(context.Background(), entry, "cron"); id == "" {
		t.Fatal("failed run missing")
	}
	var failed, warned bool
	for _, item := range recorded.All() {
		if item.Message == "task failed" && item.Level == zapcore.ErrorLevel {
			failed = true
		}
		if item.Message == "task attempt failed" && item.Level == zapcore.WarnLevel {
			warned = true
		}
	}
	if !failed || !warned {
		t.Fatalf("failure logs missing: %+v", recorded.All())
	}
}

func TestRunNowRequestID(t *testing.T) {
	s := NewScheduler(context.Background())
	defer s.Stop()
	var got string
	task := &MockTask{name: "manual", executeFunc: func(ctx context.Context) error {
		got = logger.RequestID(ctx)
		return nil
	}}
	if err := s.Add(task, TaskOptions{Schedule: "0 0 1 1 *"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunNowContext(logger.WithRequestID(t.Context(), "manual-request"), task.Name()); err != nil || got != "manual-request" {
		t.Fatalf("manual request %q: %v", got, err)
	}
	if id, err := s.RunNow(task.Name()); err != nil || got != id || id == "" {
		t.Fatalf("independent execution %q, request %q: %v", id, got, err)
	}
}

func TestSkipSurvivesUpdateAndPanic(t *testing.T) {
	s := NewScheduler(t.Context())
	started, release := make(chan struct{}), make(chan struct{})
	spec := TaskOptions{Schedule: "0 0 1 1 *", Policy: SkipIfRunning}
	if err := s.Add(NewFuncTask("job", func(context.Context) error { close(started); <-release; return nil }), spec); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := s.RunNow("job"); done <- err }()
	<-started
	if err := s.Update(NewFuncTask("job", func(context.Context) error { panic("private") }), spec); err != nil {
		close(release)
		t.Fatal(err)
	}
	if _, err := s.RunNow("job"); err == nil {
		t.Error("overlapping invocation")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunNow("job"); err != nil {
		t.Fatal(err)
	}
	if st := s.Stats()[0]; st.Failure != 1 || st.LastError != "task panicked" {
		t.Fatal(st)
	}
}

func TestPanicValueIsLoggedButNotStored(t *testing.T) {
	core, recorded := observer.New(zapcore.ErrorLevel)
	s := NewSchedulerWithLogger(t.Context(), zap.New(core))
	const secret = "panic-token-value"
	if err := s.Add(NewFuncTask("job", func(context.Context) error { panic(secret) }), TaskOptions{Schedule: "0 0 1 1 *"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunNow("job"); err != nil {
		t.Fatal(err)
	}
	if st := s.Stats()[0]; st.LastError != "task panicked" {
		t.Fatalf("panic value leaked into stats: %+v", st)
	}
	if items, _ := s.Logs().Query(LogQuery{TaskID: "job"}); len(items) != 1 || items[0].Error != "task panicked" {
		t.Fatalf("panic value leaked into task history: %+v", items)
	}
	entries := recorded.FilterMessage("task panicked").All()
	if len(entries) != 1 {
		t.Fatalf("panic log count = %d", len(entries))
	}
	if got := entries[0].ContextMap()["panic_value"]; got != secret {
		t.Fatalf("panic_value = %v", got)
	}
}

func TestTaskReservedNetworksAndPrivateRedirect(t *testing.T) {
	for _, target := range []string{"198.18.0.1", "192.0.2.42", "198.51.100.12", "203.0.113.1", "[2001:db8::1]", "[64:ff9b::7f00:1]", "[::ffff:127.0.0.1]"} {
		if ValidateHTTP(&HTTPConfig{URL: "https://" + target}) == nil {
			t.Fatalf("accepted %s", target)
		}
	}
	var landed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/target" {
			landed.Store(true)
			return
		}
		http.Redirect(w, r, "/target", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	err := RunHTTP(t.Context(), &HTTPConfig{URL: srv.URL, Method: "GET", AllowPrivateNetwork: true})
	if !errors.Is(err, HTTPStatusError(http.StatusTemporaryRedirect)) || landed.Load() {
		t.Fatalf("redirect handling: %v", err)
	}
}
