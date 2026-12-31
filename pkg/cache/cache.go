// 软件包缓存提供了一个具有多个实现（REDIS和内存）的统一缓存界面

package cache

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Opened 是一次缓存打开结果。Redis 模式下 Cache 与 Redis 共用同一个客户端。
type Opened struct {
	Cache Cache
	Redis redis.UniversalClient

	once sync.Once
	err  error
}

// Open 按配置打开缓存。Redis 模式下同时返回底层客户端，供其他组件复用。
func Open(opts ...Option) (*Opened, error) {
	cfg := defaultOptions()
	for _, opt := range opts {
		opt(cfg)
	}
	switch cfg.enabled {
	case "redis":
		c, err := NewRedisCache(cfg)
		if err != nil {
			return nil, fmt.Errorf("initialize redis cache: %w", err)
		}
		rc, ok := c.(*RedisCache)
		if !ok {
			return nil, fmt.Errorf("initialize redis cache: unexpected type %T", c)
		}
		setCacheType(UseRedis)
		return &Opened{Cache: rc, Redis: rc.Client()}, nil
	default:
		setCacheType(UseMemory)
		return &Opened{Cache: NewInMemoryCache()}, nil
	}
}

// Close 关闭缓存及其 Redis 客户端。可重复调用。
func (o *Opened) Close() error {
	if o == nil {
		return nil
	}
	o.once.Do(func() {
		closer, ok := o.Cache.(interface{ Close() error })
		if ok {
			o.err = closer.Close()
		}
	})
	return o.err
}

// NewStrict 基于配置创建缓存。请求 Redis 但初始化失败时返回错误，不回退。
func NewStrict(opts ...Option) (Cache, error) {
	opened, err := Open(opts...)
	if err != nil {
		return nil, err
	}
	return opened.Cache, nil
}

// New 保留旧的「失败回退内存」行为以兼容现有调用方，但会正确标记缓存类型并显著告警。
// 生产环境请使用 NewStrict。
func New(opts ...Option) Cache {
	c, err := NewStrict(opts...)
	if err != nil {
		log.Printf("cache: %v; FALLING BACK to in-memory cache (per-process: NOT shared between instances, "+
			"invalidations and RBAC version bumps will NOT propagate)", err)
		setCacheType(UseMemory)
		return NewInMemoryCache()
	}
	return c
}

// Cache interface mirrors the go-redis/v9 API
type Cache interface {
	Ping(ctx context.Context) error

	Set(ctx context.Context, key string, value []byte, expiration time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)

	Incr(ctx context.Context, key string, delta int64) (int64, error)
	Decr(ctx context.Context, key string, delta int64) (int64, error)

	SetNX(ctx context.Context, key string, value []byte, expiration time.Duration) (bool, error)
	Expire(ctx context.Context, key string, expiration time.Duration) (bool, error)

	MSet(ctx context.Context, values map[string][]byte, expiration time.Duration) error
	MGet(ctx context.Context, keys []string) (map[string][]byte, error)

	Flush(ctx context.Context) error
	Keys(ctx context.Context, pattern string) ([]string, error)

	Eval(ctx context.Context, script string, keys []string, args ...any) (any, error)
}

// PatternCache 支持模式匹配的缓存接口
// 实现此接口的缓存可以使用高效的模式匹配（如 Redis SCAN）
type PatternCache interface {
	Cache
	// SupportsPattern 返回是否支持高效的模式匹配
	// 如果返回 true，Keys 方法会使用 SCAN 等非阻塞方式
	// 如果返回 false，Keys 方法可能使用简单的遍历
	SupportsPattern() bool
}
