package cache

import (
	"net"
	"strconv"
	"strings"
	"time"
)

// Option 定义一个函数类型，用来修改 config
type Option func(*config)

// config 持有内部设置
type config struct {
	enabled        string
	addrs          []string
	password       string
	db             int
	tlsEnabled     bool
	clusterEnabled bool
	masterName     string

	// circuit breaker
	cbMaxRequests uint32
	cbInterval    time.Duration
	cbTimeout     time.Duration
}

func NewConfig() *config {
	return defaultOptions()
}

// 默认配置
func defaultOptions() *config {
	return &config{
		enabled:        "memory", // 默认使用内存缓存
		addrs:          []string{"127.0.0.1:6379"},
		password:       "",
		db:             0,
		clusterEnabled: false,
		masterName:     "",

		cbMaxRequests: 5,
		cbInterval:    60 * time.Second,
		cbTimeout:     10 * time.Second,
	}
}

// WithConnString 用于一次性设置多个节点
func WithConnString(conn string) Option {
	return func(o *config) {
		o.addrs = strings.Split(conn, ",")
	}
}

// WithStandaloneAddr 用于单节点模式
func WithStandaloneAddr(host string, port int) Option {
	return func(o *config) {
		o.addrs = []string{net.JoinHostPort(host, strconv.Itoa(port))}
	}
}

// WithPassword 设置密码
func WithPassword(pwd string) Option {
	return func(o *config) { o.password = pwd }
}

// WithDatabase 设置数据库
func WithDatabase(db int) Option {
	return func(o *config) { o.db = db }
}

// WithClusterMode 设置集群模式
func WithClusterMode(masterName string, addrs ...string) Option {
	return func(o *config) {
		o.clusterEnabled = true
		o.masterName = masterName
		o.addrs = addrs
	}
}

// WithCircuitBreaker 设置熔断器
func WithCircuitBreaker(maxReq uint32, interval, timeout time.Duration) Option {
	return func(o *config) {
		o.cbMaxRequests = maxReq
		o.cbInterval = interval
		o.cbTimeout = timeout
	}
}

// WithTLS 为 Redis 连接启用 TLS 1.2。
func WithTLS(on bool) Option {
	return func(o *config) { o.tlsEnabled = on }
}

// WithEnabled 设置启用
func WithEnabled(enabled string) Option {
	return func(o *config) {
		o.enabled = enabled
	}
}
