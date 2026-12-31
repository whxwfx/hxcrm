package config

import (
	"fmt"
	"strings"
	"time"
)

type ServerConfig struct {
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout"`
	StartupTimeout  time.Duration `mapstructure:"startup_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	TrustedProxies  string        `mapstructure:"trusted_proxies"`
	Port            int           `mapstructure:"port"`
	Host            string        `mapstructure:"host"`
	Mode            string        `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"`
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Database        string        `mapstructure:"database"`
	DSN             string        `mapstructure:"dsn"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxLifetime     time.Duration `mapstructure:"max_lifetime"`
	DebugSQLEnabled bool          `mapstructure:"debug_sql_enabled"`
}

type CacheConfig struct {
	Enabled       string        `mapstructure:"enabled"` // memory | redis
	Host          string        `mapstructure:"host"`
	Port          int           `mapstructure:"port"`
	Password      string        `mapstructure:"password"`
	Db            int           `mapstructure:"db"`
	TLS           bool          `mapstructure:"tls"`
	CbMaxRequests uint32        `mapstructure:"cb_max_requests"`
	CbInterval    time.Duration `mapstructure:"cb_interval"`
	CbTimeout     time.Duration `mapstructure:"cb_timeout"`
}

type MQConfig struct {
	URL            string        `mapstructure:"url"` // amqp://... 或 memory
	ReconnectDelay time.Duration `mapstructure:"reconnect_delay"`
	MaxRetries     int           `mapstructure:"max_retries"`
	PoolSize       int           `mapstructure:"pool_size"`
	PublishTimeout time.Duration `mapstructure:"publish_timeout"`
	ConnectTimeout time.Duration `mapstructure:"connect_timeout"`
	Prefetch       int           `mapstructure:"prefetch"`
}

type EventBusConfig struct {
	Type                string        `mapstructure:"type"`
	MaxEventQueueSize   int           `mapstructure:"max_event_queue_size"`
	EventProcessTimeout time.Duration `mapstructure:"event_process_timeout"`
	QueuePrefix         string        `mapstructure:"queue_prefix"`
	ExchangeName        string        `mapstructure:"exchange_name"`
	Durable             bool          `mapstructure:"durable"`
	AutoDelete          bool          `mapstructure:"auto_delete"`
}

type LoggerConfig struct {
	Level       string   `mapstructure:"level"`
	Encoding    string   `mapstructure:"encoding"`
	OutputPaths []string `mapstructure:"output_paths"`
	MaxSizeMB   int64    `mapstructure:"max_size_mb"`
}

type MetricsConfig struct {
	Addr  string `mapstructure:"addr"`
	Token string `mapstructure:"token"`
}

type DocsConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

type IAMConfig struct {
	Application   string `mapstructure:"application"`
	Audience      string `mapstructure:"audience"`
	TokenIssuer   string `mapstructure:"token_issuer"`
	ClientID      string `mapstructure:"client_id"`
	ClientSecret  string `mapstructure:"client_secret" json:"-"`
	LoginURL      string `mapstructure:"login_url"`
	RedirectURI   string `mapstructure:"redirect_uri"`
	BaseURL       string `mapstructure:"base_url"`
	ServiceID     string `mapstructure:"service_id"`
	ServiceSecret string `mapstructure:"service_secret" json:"-"`
}

type ChannelConfig struct {
	BaseURL       string `mapstructure:"base_url"`
	APIKey        string `mapstructure:"api_key"`
	Account       string `mapstructure:"account"`
	Channels      string `mapstructure:"channels"`
	RetentionDays int    `mapstructure:"retention_days"`
}
type HXGoAIConfig struct {
	BaseURL    string        `mapstructure:"base_url"`
	APIKey     string        `mapstructure:"api_key" json:"-"`
	Model      string        `mapstructure:"model"`
	Timeout    time.Duration `mapstructure:"timeout"`
	MicrosPerK int64         `mapstructure:"micros_per_k"`
	MaxMicros  int64         `mapstructure:"max_micros"`
}
type Config struct {
	Channel  ChannelConfig   `mapstructure:"channel"`
	HXGoAI   HXGoAIConfig    `mapstructure:"hxgoai"`
	IAM      IAMConfig       `mapstructure:"iam"`
	Server   *ServerConfig   `mapstructure:"server"`
	Database *DatabaseConfig `mapstructure:"database"`
	Cache    *CacheConfig    `mapstructure:"cache"`
	MQ       *MQConfig       `mapstructure:"mq"`
	EventBus *EventBusConfig `mapstructure:"eventbus"`
	Logger   *LoggerConfig   `mapstructure:"logger"`
	Metrics  *MetricsConfig  `mapstructure:"metrics"`
	Docs     *DocsConfig     `mapstructure:"docs"`
}

func (c *Config) GetServerConfig() *ServerConfig {
	if c == nil {
		return nil
	}
	return c.Server
}

func (c *Config) GetDatabaseConfig() *DatabaseConfig {
	if c == nil {
		return nil
	}
	return c.Database
}

func (c *Config) GetCacheConfig() *CacheConfig {
	if c == nil {
		return nil
	}
	return c.Cache
}

func (c *Config) GetMQConfig() *MQConfig {
	if c == nil {
		return nil
	}
	return c.MQ
}

func (c *Config) GetEventBusConfig() *EventBusConfig {
	if c == nil {
		return nil
	}
	return c.EventBus
}

func (c *Config) GetLoggerConfig() *LoggerConfig {
	if c == nil {
		return nil
	}
	return c.Logger
}

func (c *Config) GetMetricsConfig() *MetricsConfig {
	if c == nil {
		return nil
	}
	return c.Metrics
}

func (c *Config) GetDocsConfig() *DocsConfig {
	if c == nil {
		return nil
	}
	return c.Docs
}

func (s *ServerConfig) Addr() string {
	if s == nil {
		return ":8080"
	}
	host := strings.TrimSpace(s.Host)
	port := s.Port
	if port <= 0 {
		port = 8080
	}
	if host == "" {
		return fmt.Sprintf(":%d", port)
	}
	return fmt.Sprintf("%s:%d", host, port)
}
