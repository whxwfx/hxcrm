package task

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

func TestTimerAddStartRemoveByName(t *testing.T) {
	tm := NewTimer(cron.WithSeconds())
	var hits atomic.Int32
	id, err := tm.AddTaskByFunc("system", "*/1 * * * * *", func() { hits.Add(1) }, "tick")
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if id == 0 {
		t.Fatal("expected non-zero entry id")
	}
	tm.StartCron("system")
	time.Sleep(1200 * time.Millisecond)
	tm.RemoveCronTask("system", id)
	tm.StopCron("system")
	if hits.Load() == 0 {
		t.Fatal("expected task to run at least once")
	}
	group, ok := tm.FindCron("system")
	if !ok {
		t.Fatal("system group should remain after stop")
	}
	if _, exists := group.Tasks()[id]; exists {
		t.Fatal("task should be removed")
	}
}

func TestTimerClearAndStop(t *testing.T) {
	tm := NewTimer()
	if _, err := tm.AddTaskByFunc("jobs", "0 * * * *", func() {}, "hourly"); err != nil {
		t.Fatalf("add: %v", err)
	}
	tm.StartAll()
	tm.Clear("jobs")
	if _, ok := tm.FindCron("jobs"); ok {
		t.Fatal("jobs group should be cleared")
	}
	if _, err := tm.AddTaskByFunc("jobs", "0 * * * *", func() {}, "hourly"); err != nil {
		t.Fatalf("re-add: %v", err)
	}
	tm.StopAll()
}
