package mq

import (
	"context"
	"errors"
	"fmt"
)

// NewMemory 返回进程内消息队列，语义与手动确认对齐。测试和明确不连接代理的调用方使用它。
func NewMemory() MessageQueue {
	return newMemoryMQ()
}

// NewMQ 创建 RabbitMQ 客户端。内存模式必须由调用方明确选择。
func NewMQ(config *Config) (MessageQueue, error) {
	if config == nil {
		return nil, errors.New("config is nil")
	}
	cfg := *config
	applyMQDefaults(&cfg)

	rabbit, err := newRabbitMQ(&cfg)
	if err != nil {
		return nil, err
	}

	wait := cfg.ConnectTimeout

	waitCtx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	if err := rabbit.WaitForConnection(waitCtx); err != nil {
		rabbit.Close()
		return nil, fmt.Errorf("RabbitMQ not ready within %v: %w", wait, err)
	}

	return rabbit, nil
}

func applyMQDefaults(cfg *Config) {
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = defaultConnectTimeout
	}
	if cfg.URL == "" {
		cfg.URL = defaultConfig.URL
	}
	if cfg.ReconnectDelay == 0 {
		cfg.ReconnectDelay = defaultConfig.ReconnectDelay
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = defaultConfig.MaxRetries
	}
	if cfg.PoolSize <= 0 {
		cfg.PoolSize = defaultConfig.PoolSize
	}
	if cfg.PublishTimeout == 0 {
		cfg.PublishTimeout = defaultConfig.PublishTimeout
	}
	if cfg.Prefetch <= 0 {
		cfg.Prefetch = defaultConfig.Prefetch
	}
}
