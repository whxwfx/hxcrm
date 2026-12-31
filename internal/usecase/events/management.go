package events

import (
	"context"
	"errors"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/task"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// StatusReader 只提供事件健康和统计快照。
type StatusReader interface {
	GetStats() *EventStats
	GetHealth() *EventHealth
}

type Management struct {
	bus StatusReader
}

// NewManagement 构造管理实现。bus 可为 nil。
func NewManagement(bus StatusReader) *Management {
	return &Management{bus: bus}
}

func (m *Management) GetHealth(_ context.Context) (*spec.EventHealthView, error) {
	if m == nil || m.bus == nil {
		return &spec.EventHealthView{
			Healthy:   false,
			Running:   false,
			LastError: "event bus unavailable",
			CheckedAt: time.Now(),
		}, nil
	}
	h := m.bus.GetHealth()
	if h == nil {
		return &spec.EventHealthView{
			Healthy:   false,
			Running:   false,
			LastError: "health unavailable",
			CheckedAt: time.Now(),
		}, nil
	}
	snap := h.Snapshot()
	return &spec.EventHealthView{
		Healthy:   snap.Healthy,
		Running:   snap.Running,
		LastError: snap.LastError,
		CheckedAt: snap.CheckedAt,
	}, nil
}

func (m *Management) GetStats(_ context.Context) (*spec.EventStatsView, error) {
	if m == nil || m.bus == nil {
		return &spec.EventStatsView{}, nil
	}
	st := m.bus.GetStats()
	if st == nil {
		return &spec.EventStatsView{}, nil
	}
	if st.HistoryError != nil {
		return nil, ecode.WrapCode("events.GetStats", ecode.ErrCodeInternalError, "", st.HistoryError)
	}
	recent := make([]spec.EventRecordView, len(st.Recent))
	for i, r := range st.Recent {
		recent[i] = spec.EventRecordView(r)
	}
	return &spec.EventStatsView{
		Recent:      recent,
		Published:   st.Published,
		Consumed:    st.Consumed,
		Failed:      st.Failed,
		Pending:     st.Pending,
		Subscribers: st.Subscribers,
	}, nil
}

// Task 返回可供调度器注册的只读探测方法。
func (m *Management) Task() task.MethodHandler {
	return func(ctx context.Context, _ map[string]any) error {
		h, err := m.GetHealth(ctx)
		if err != nil {
			return err
		}
		if !h.Healthy {
			return errors.New("event bus unhealthy")
		}
		return nil
	}
}
