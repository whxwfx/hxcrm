package eventbus

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

// EventBusConfig 事件总线配置。队列实现由 pkg/mq 决定，这里只保留事件侧参数。
type EventBusConfig struct {
	Observe             func(context.Context, events.Activity) `mapstructure:"-"`
	Journal             *logger.Config                         `mapstructure:"-"`
	EventProcessTimeout time.Duration                          `mapstructure:"event_process_timeout"` // 单次处理超时
	QueuePrefix         string                                 `mapstructure:"queue_prefix"`
	ExchangeName        string                                 `mapstructure:"exchange_name"`
	Durable             bool                                   `mapstructure:"durable"`
	AutoDelete          bool                                   `mapstructure:"auto_delete"`
}

// CreateEventBus 创建事件总线。queue 为空时返回错误；内存还是 RabbitMQ 由调用方注入的队列决定。
func CreateEventBus(cfg *EventBusConfig, queue mq.MessageQueue, log *zap.SugaredLogger) (events.EventBus, error) {
	if queue == nil {
		return nil, fmt.Errorf("event bus requires message queue")
	}
	if cfg == nil {
		cfg = &EventBusConfig{}
	}
	if cfg.EventProcessTimeout <= 0 {
		cfg.EventProcessTimeout = defaultProcessTimeout
	}
	return newBus(queue, *cfg, log), nil
}
