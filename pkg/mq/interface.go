package mq

import "context"

// Table 消息头表，键值对映射
type Table map[string]any

// Queue 队列信息
type Queue struct {
	Name      string // 队列名称
	Messages  int    // 队列中的消息数量
	Consumers int    // 消费者数量
}

// HealthCheckResult 健康检查结果结构体
type HealthCheckResult struct {
	TotalConnections     int          `json:"total_connections"`
	AvailableConnections int          `json:"available_connections"`
	Queues               int          `json:"queues"`
	Closed               bool         `json:"closed"`
	Connections          []Connection `json:"connections"`
}

// Connection 单条连接状态。URL 中的密码已遮盖。
type Connection struct {
	URL       string `json:"url"`
	Available bool   `json:"available"`
}

// DeclareOptions 是声明队列时交给代理的参数。零值表示非持久、不自动删除、非独占，并等待代理确认。
type DeclareOptions struct {
	Durable    bool  // 代理重启后保留队列
	AutoDelete bool  // 最后一个消费者断开后删除队列
	Exclusive  bool  // 仅声明它的连接可以访问，连接关闭后删除
	NoWait     bool  // 不等待代理确认
	Args       Table // 队列参数，例如死信交换机
}

// ConsumeOptions 是注册消费者时交给代理的参数。零值是手动确认。
type ConsumeOptions struct {
	// Context 可选，取消后停止当前消费者及其重连，不关闭共享队列。
	Context context.Context
	// AutoAck 为 true 时，代理在把消息交给处理函数之前就确认。
	// 适合允许丢失、追求吞吐的场景。为 false 时由处理函数 Ack 或 Nack，处理中断后消息还会回来。
	AutoAck   bool
	Exclusive bool  // 不允许同一队列上再有其他消费者
	NoLocal   bool  // 不接收本连接发布的消息
	NoWait    bool  // 不等待代理确认
	Args      Table // 消费者参数
}

// MessageQueue 消息队列核心能力：声明、查询、发布与消费。
// 连接等待、健康检查与关闭由 MQLifecycle 负责，具体实现同时满足这两个接口。
type MessageQueue interface {
	// DeclareQueue 声明队列。断线重连后会按同样的参数重新声明。
	DeclareQueue(queueName string, opt DeclareOptions) error
	GetQueue(queueName string) (*Queue, error)
	// PublishSync 把消息发到默认交换机，路由键为队列名，并等待这条消息的确认。
	// ctx 负责取消和截止时间。没有截止时间时，使用配置里的 PublishTimeout。
	PublishSync(ctx context.Context, queueName string, body []byte) error
	// PublishToExchange 把消息发到交换机并等待确认。ctx 的语义与 PublishSync 相同。
	PublishToExchange(ctx context.Context, exchange, key string, body []byte) error
	// Consume 注册消费者后立即返回，断线后会重新拉起，直到 Close。
	// opt.AutoAck 为 false 时，处理函数必须调用 Ack、Nack 或 Reject；返回前仍未确认的，第一次重新入队，再次投递仍未确认则丢弃。
	// opt.AutoAck 为 true 时，消息在进入处理函数前已经确认，这三个方法为空操作。
	Consume(queueName, consumer string, opt ConsumeOptions, handler func(*Delivery)) error
}

// MQLifecycle 连接与资源管理，不放进 MessageQueue。
type MQLifecycle interface {
	// WaitForConnection 等到至少一条连接可用，或 ctx 结束。
	WaitForConnection(ctx context.Context) error
	HealthCheck() HealthCheckResult
	Close()
}
