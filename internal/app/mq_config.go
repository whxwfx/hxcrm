package app

// 启动顺序 6：把应用配置转成 MQ / EventBus 使用的结构。

import (
	"github.com/whxwfx/hxgoai-scaffold/config"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events/eventbus"
	"github.com/whxwfx/hxgoai-scaffold/pkg/mq"
)

func ConvertToMQConfig(cfg *config.MQConfig) *mq.Config {
	if cfg == nil {
		return &mq.Config{}
	}
	return &mq.Config{
		URL:            cfg.URL,
		ReconnectDelay: cfg.ReconnectDelay,
		MaxRetries:     cfg.MaxRetries,
		PoolSize:       cfg.PoolSize,
		PublishTimeout: cfg.PublishTimeout,
		ConnectTimeout: cfg.ConnectTimeout,
		Prefetch:       cfg.Prefetch,
	}
}

func ConvertToEventBusConfig(cfg *config.EventBusConfig) *eventbus.EventBusConfig {
	if cfg == nil {
		return &eventbus.EventBusConfig{}
	}
	return &eventbus.EventBusConfig{
		EventProcessTimeout: cfg.EventProcessTimeout,
		QueuePrefix:         cfg.QueuePrefix,
		ExchangeName:        cfg.ExchangeName,
		Durable:             cfg.Durable,
		AutoDelete:          cfg.AutoDelete,
	}
}
