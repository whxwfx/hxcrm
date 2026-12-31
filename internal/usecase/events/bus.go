package events

import "context"

// EventBus 事件总线接口。
// 可运行实现在 eventbus，发布和消费走 pkg/mq，不在这里再做一套进程内队列。
type EventBus interface {
	Publisher
	Subscriber

	// Start 启动事件总线。
	Start(ctx context.Context) error

	// Stop 停止事件总线。停止时等待已经接收的任务完成。
	Stop() error

	// Close 关闭事件总线并释放本总线持有的资源。共享的消息队列由应用生命周期关闭。
	Close() error

	// Pending returns nil when queue depth is unknown.
	Pending() *int64

	// GetStats 获取事件统计信息。
	GetStats() *EventStats

	// GetHealth 获取事件健康状态。
	GetHealth() *EventHealth
}
