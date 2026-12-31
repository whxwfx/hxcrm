package handles

import (
	"context"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
)

// mapToStruct 将 map 转换为 struct。
func mapToStruct[T any](m map[string]any, out *T) error {
	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to marshal map: %w", err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("failed to unmarshal to struct: %w", err)
	}
	return nil
}

// eventPayload 取出已经转换好的负载。队列消息会先由 wrapEventHandler 转成目标类型。
func eventPayload[T any](event events.Event) (T, error) {
	var zero T
	if event == nil {
		return zero, events.ErrInvalidEvent
	}
	value, ok := event.Payload().(T)
	if !ok {
		return zero, events.ErrInvalidEvent
	}
	return value, nil
}

func convertPayload[T any](raw any) (T, error) {
	var zero T
	if typed, ok := raw.(T); ok {
		return typed, nil
	}
	if payloadMap, ok := raw.(map[string]any); ok {
		if err := mapToStruct(payloadMap, &zero); err != nil {
			return zero, err
		}
		return zero, nil
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return zero, err
	}
	if err := json.Unmarshal(data, &zero); err != nil {
		return zero, err
	}
	return zero, nil
}

// wrapEventHandler 把队列里的通用负载转成 T，再交给业务处理器。
func wrapEventHandler[T any](eventType string, handler events.Handler) events.Handler {
	return events.HandlerFunc(func(ctx context.Context, event events.Event) error {
		if event == nil {
			return events.ErrInvalidEvent
		}
		if event.EventType() != eventType {
			return fmt.Errorf("event type mismatch: expected %s, got %s", eventType, event.EventType())
		}
		payload, err := convertPayload[T](event.Payload())
		if err != nil {
			return fmt.Errorf("invalid payload for %s: %w", eventType, err)
		}
		return handler.Handle(ctx, events.NewEvent(eventType, payload, event.Meta()))
	})
}

// RegisterEventHandler 注册带负载类型的事件处理器。
func RegisterEventHandler[T any](registry events.Subscriber, eventType string, handler events.Handler) error {
	if err := registry.Subscribe(eventType, wrapEventHandler[T](eventType, handler)); err != nil {
		return fmt.Errorf("failed to subscribe %s: %w", eventType, err)
	}
	return nil
}

// RegisterMultipleHandlers 批量注册已经实现 events.Handler 的处理器。
func RegisterMultipleHandlers(registry events.Subscriber, handlers map[string]any, log *zap.SugaredLogger) error {
	for eventType, handler := range handlers {
		h, ok := handler.(events.Handler)
		if !ok {
			return fmt.Errorf("invalid handler type for event %s", eventType)
		}
		if err := registry.Subscribe(eventType, h); err != nil {
			return fmt.Errorf("failed to subscribe %s: %w", eventType, err)
		}
		if log != nil {
			log.Infow("event handler registered", "event", eventType)
		}
	}
	return nil
}
