package httpserver

import "time"

// OptionConfig 选项配置
type OptionConfig struct {
	GinMode         string
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

// Option 选项配置服务器
type Option func(*OptionConfig)

// WithAddress 用address设置监听地址
func WithAddress(addr string) Option {
	return func(c *OptionConfig) {
		c.Addr = addr
	}
}

// WithReadTimeout设置了阅读整个请求的最大持续时间。
func WithReadTimeout(d time.Duration) Option {
	return func(c *OptionConfig) {
		c.ReadTimeout = d
	}
}

// WithWriteTimeout将最大持续时间设置为正确的响应写入。
func WithWriteTimeout(d time.Duration) Option {
	return func(c *OptionConfig) {
		c.WriteTimeout = d
	}
}

// WithIdleTimeout设置了等待下一个请求的最长时间。
func WithIdleTimeout(d time.Duration) Option {
	return func(c *OptionConfig) {
		c.IdleTimeout = d
	}
}

// WithShutdownTimeout设置了优雅关闭的超时。
func WithShutdownTimeout(d time.Duration) Option {
	return func(c *OptionConfig) {
		c.ShutdownTimeout = d
	}
}

// WithGinMode设置gin模式（调试，发布，测试）。
func WithGinMode(mode string) Option {
	return func(c *OptionConfig) {
		if mode != "" {
			c.GinMode = mode
		}
	}
}
