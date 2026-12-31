package events

import "context"

// Transport 事件传输接口。
// 负责底层事件的发布和消费。当前传输实现是 pkg/mq，由 eventbus 使用。
type Transport interface {
	// Publish 发布事件到传输层。
	Publish(ctx context.Context, event Event) error

	// Consume 消费指定类型的事件。
	Consume(ctx context.Context, eventType string, handler Handler) error

	// Close 关闭传输层。
	Close() error
}
