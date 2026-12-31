package events

import "sync"

// StandardEvent 标准事件实现。字段在创建后不再修改。
type StandardEvent struct {
	eventType string
	payload   any
	meta      map[string]any

	mu sync.RWMutex
}

// NewEvent 创建一个泛型事件。meta 会被复制，调用方随后修改原 map 不会影响事件。
func NewEvent[T any](eventType string, payload T, meta map[string]any) Event {
	return &StandardEvent{
		eventType: eventType,
		payload:   payload,
		meta:      cloneMeta(meta),
	}
}

// NewAnyEvent 创建一个通用事件。
func NewAnyEvent(eventType string, payload any) Event {
	return NewEvent(eventType, payload, nil)
}

// EventType 返回事件类型。
func (e *StandardEvent) EventType() string {
	return e.eventType
}

// Payload 返回事件负载。
func (e *StandardEvent) Payload() any {
	return e.payload
}

// Meta 返回元数据副本。
func (e *StandardEvent) Meta() map[string]any {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return cloneMeta(e.meta)
}
