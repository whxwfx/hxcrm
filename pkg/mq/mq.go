// Package mq 提供 RabbitMQ 与进程内内存两种消息队列。
//
// RabbitMQ 实现按这些用法组织连接：
//   - 池中每个槽位是一条 TCP 连接，上面只挂一个发布通道。发布在该通道上串行，并用 publisher confirm 等待本条消息的确认。
//   - 每个消费者使用自己的通道，并设置 prefetch，避免无界推送。
//   - 连接或发布通道断开后按退避一直重连，重新声明已登记的队列，并拉起消费者。
//   - 消息以持久化方式发布，并打开 mandatory。无法路由时返回错误，而不是静默丢弃。
package mq

import (
	"errors"
	"time"
)

const (
	defaultConnectTimeout = 15 * time.Second
	defaultHeartbeat      = 10 * time.Second
	defaultDialTimeout    = 10 * time.Second
	defaultPrefetch       = 16
	maxReconnectDelay     = 30 * time.Second
	memoryQueueCapacity   = 1000
	appID                 = "hxgoai"
)

var (
	// ErrPublishTimeout 等待 publisher confirm 超时。消息可能已经进入代理，调用方需要按至少一次来处理。
	ErrPublishTimeout = errors.New("publish confirmation timeout")
	// ErrPublishNack 代理拒绝了这条消息。
	ErrPublishNack = errors.New("received nack for published message")
	// ErrUnroutable mandatory 发布没有匹配到队列。
	ErrUnroutable = errors.New("message was not routed")
	// ErrNoAvailableConnection 池中没有可用连接。
	ErrNoAvailableConnection = errors.New("no available connection in pool")
	// ErrQueueNotExists 队列还没有声明。
	ErrQueueNotExists = errors.New("queue not exists")
	// ErrConsumerExists 同一个队列上的消费者标签已经注册。
	ErrConsumerExists = errors.New("consumer already exists")
	// ErrClosed 客户端已经关闭。
	ErrClosed = errors.New("mq is closed")
)

// Config 是 RabbitMQ 客户端配置。
type Config struct {
	// URL 代理地址，例如 amqp://guest:guest@127.0.0.1:5672/。
	URL string
	// ReconnectDelay 断线后第一次重试前的等待。之后按指数退避放大，直到上限。
	ReconnectDelay time.Duration
	// MaxRetries 退避放大的步数。连接会一直重试到 Close，不会在步数用完后放弃。
	MaxRetries int
	// PoolSize 发布连接数。每个槽位一条 TCP 连接加一个 confirm 通道。
	PoolSize int
	// PublishTimeout 等待 publisher confirm 的时间。
	PublishTimeout time.Duration
	// ConnectTimeout 启动时等待至少一条连接就绪的时间，超时则启动失败。0 表示 15s。
	ConnectTimeout time.Duration
	// Prefetch 每个消费者通道的未确认消息上限。0 表示使用默认值。
	Prefetch int
}

var defaultConfig = Config{
	URL:            "amqp://guest:guest@127.0.0.1:5672/",
	ReconnectDelay: 5 * time.Second,
	MaxRetries:     5,
	PoolSize:       10,
	PublishTimeout: 30 * time.Second,
	Prefetch:       defaultPrefetch,
}

type queueDecl struct {
	name       string
	durable    bool
	autoDelete bool
	exclusive  bool
	noWait     bool
	args       Table
	// owner 是独占队列所属的连接槽位。普通队列为 -1，重连时每个槽位都会重新声明。
	owner int
}
