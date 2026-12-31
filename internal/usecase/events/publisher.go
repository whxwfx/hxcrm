package events

import (
	"context"
	"fmt"
	"log/slog"
)

// Publisher 事件发布接口。
type Publisher interface {
	Publish(ctx context.Context, event Event) error
}

// DiscardPublisher 丢弃全部事件。用于尚未接上事件总线的组装。
type DiscardPublisher struct{}

func (DiscardPublisher) Publish(context.Context, Event) error { return nil }

// Emit 发布一条没有元数据的事件。发布器为空时直接返回。
func Emit(ctx context.Context, p Publisher, eventType string, payload any) {
	if p == nil {
		return
	}
	if err := p.Publish(ctx, NewEvent(eventType, payload, nil)); err != nil {
		slog.ErrorContext(ctx, "event publication failed", "kind", eventType, "error_type", fmt.Sprintf("%T", err))
	}
}
