package events

// Subscriber 事件订阅接口。
type Subscriber interface {
	// Subscribe 订阅指定类型的事件。
	Subscribe(eventType string, handler Handler) error

	// Unsubscribe 取消订阅指定类型的事件。
	Unsubscribe(eventType string, handler Handler) error
}
