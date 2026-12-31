package usecase

import (
	"context"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
)

// EventUseCase 事件中心管理用例（前端运维面板）。
type EventUseCase interface {
	GetHealth(ctx context.Context) (*spec.EventHealthView, error)
	GetStats(ctx context.Context) (*spec.EventStatsView, error)
}

// NewEvent 直接返回 events 包实现，不做 service 包装。
func NewEvent(bus events.EventBus) (EventUseCase, TaskProvider) {
	svc := events.NewManagement(bus)
	return svc, svc
}
