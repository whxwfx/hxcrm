package database

import (
	"time"
)

// config 持有内部设置
type config struct {
	DSN             string
	MaxIdleConns    int
	MaxOpenConns    int
	MaxLifetime     time.Duration
	DebugSQLEnabled bool
}

// Option 是配置函数类型
type Option func(*config)

// DefaultConfig 返回默认配置
func DefaultConfig() *config {
	return &config{
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		MaxLifetime:     60 * time.Minute,
		DebugSQLEnabled: false,
	}
}

// 以下是一些 Option 配置函数
func WithDSN(dsn string) Option {
	return func(cfg *config) {
		cfg.DSN = dsn
	}
}

// WithMaxIdleConns 设置最大空闲连接数
func WithMaxIdleConns(n int) Option {
	return func(cfg *config) {
		cfg.MaxIdleConns = n
	}
}

// WithMaxOpenConns 设置最大打开连接数
func WithMaxOpenConns(n int) Option {
	return func(cfg *config) {
		cfg.MaxOpenConns = n
	}
}

// WithMaxLifetime 设置连接最大生存时间
func WithMaxLifetime(d time.Duration) Option {
	return func(cfg *config) {
		cfg.MaxLifetime = d
	}
}

// WithDebugSQL 设置是否启用 SQL 调试
func WithDebugSQL(enabled bool) Option {
	return func(cfg *config) {
		cfg.DebugSQLEnabled = enabled
	}
}
