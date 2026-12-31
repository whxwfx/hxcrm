package events_test

import (
	"context"
	"testing"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
)

type stubBus struct {
	health *events.EventHealth
	stats  *events.EventStats
}

func (s *stubBus) Publish(context.Context, events.Event) error { return nil }
func (s *stubBus) Subscribe(string, events.Handler) error      { return nil }
func (s *stubBus) Unsubscribe(string, events.Handler) error    { return nil }
func (s *stubBus) Start(context.Context) error                 { return nil }
func (s *stubBus) Stop() error                                 { return nil }
func (s *stubBus) Close() error                                { return nil }
func (s *stubBus) GetStats() *events.EventStats                { return s.stats }
func (s *stubBus) GetHealth() *events.EventHealth              { return s.health }

func TestManagementHealthAndStats(t *testing.T) {
	h := events.NewEventHealth()
	h.Mark(true, true, "")
	st := &events.EventStats{Published: 3, Consumed: 2, Failed: 1, Subscribers: 1}
	svc := events.NewManagement(&stubBus{health: h, stats: st})

	hv, err := svc.GetHealth(context.Background())
	if err != nil || hv == nil || !hv.Healthy || !hv.Running {
		t.Fatalf("health = %+v err=%v", hv, err)
	}
	if hv.CheckedAt.IsZero() {
		t.Fatal("checkedAt empty")
	}
	sv, err := svc.GetStats(context.Background())
	if err != nil || sv.Published != 3 || sv.Consumed != 2 || sv.Failed != 1 {
		t.Fatalf("stats = %+v err=%v", sv, err)
	}
}

func TestManagementNilBus(t *testing.T) {
	svc := events.NewManagement(nil)
	hv, err := svc.GetHealth(context.Background())
	if err != nil || hv.Healthy || hv.Running {
		t.Fatalf("nil bus health = %+v err=%v", hv, err)
	}
	if time.Since(hv.CheckedAt) > time.Minute {
		t.Fatalf("unexpected checkedAt %v", hv.CheckedAt)
	}
}
