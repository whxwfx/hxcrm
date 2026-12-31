package cache

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker"
)

const (
	PingFunc   = "Ping"
	SetFunc    = "Set"
	GetFunc    = "Get"
	DeleteFunc = "Delete"
	ExistsFunc = "Exists"
	IncrFunc   = "Incr"
	DecrFunc   = "Decr"
	SetNXFunc  = "SetNX"
	ExpireFunc = "Expire"
	MSetFunc   = "MSet"
	MGetFunc   = "MGet"
	FlushFunc  = "Flush"
	KeysFunc   = "Keys"
	EvalFunc   = "Eval"

	defaultRedisScanCount = 100
	maxRedisScanCount     = 1000
	defaultPingTimeout    = 5 * time.Second
)

// RedisCache 基于 Redis 实现缓存接口。
type RedisCache struct {
	client   redis.UniversalClient
	breaker  *gobreaker.CircuitBreaker
	once     sync.Once
	closeErr error
}

// NewRedisCache 创建 Redis 缓存实例。
func NewRedisCache(cfg *config) (Cache, error) {
	if cfg == nil {
		return nil, NewCacheError(
			ErrorTypeNotInitialized,
			"redis config is nil",
		)
	}

	if len(cfg.addrs) == 0 {
		return nil, NewCacheError(
			ErrorTypeNotInitialized,
			"redis address is empty",
		)
	}

	for _, addr := range cfg.addrs {
		if err := validateAddr(addr); err != nil {
			return nil, WrapError(
				err,
				ErrorTypeNotInitialized,
				"invalid redis address",
			)
		}
	}

	client := newRedisClient(cfg)

	timeout := cfg.cbTimeout
	if timeout <= 0 {
		timeout = defaultPingTimeout
	}

	breaker := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "RedisCache",
		MaxRequests: cfg.cbMaxRequests,
		Interval:    cfg.cbInterval,
		Timeout:     timeout,

		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 5
		},

		// Redis.Nil 表示键不存在，不应当被视为 Redis 故障。
		// 调用方取消请求也不应计入 Redis 故障。
		IsSuccessful: redisCallOK,
	})

	return &RedisCache{
		client:  client,
		breaker: breaker,
	}, nil
}

// newRedisClient 创建 Redis 客户端。
func newRedisClient(cfg *config) redis.UniversalClient {
	var tlsConfig *tls.Config
	if cfg.tlsEnabled {
		tlsConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	if cfg.clusterEnabled || cfg.masterName != "" || len(cfg.addrs) > 1 {
		return redis.NewUniversalClient(&redis.UniversalOptions{
			Addrs:      cfg.addrs,
			Password:   cfg.password,
			MasterName: cfg.masterName,
			DB:         cfg.db,
			TLSConfig:  tlsConfig,
		})
	}

	return redis.NewClient(&redis.Options{
		Addr:      cfg.addrs[0],
		Password:  cfg.password,
		DB:        cfg.db,
		TLSConfig: tlsConfig,
	})
}

// Client 返回底层 Redis 客户端。
func (r *RedisCache) Client() redis.UniversalClient {
	if r == nil {
		return nil
	}

	return r.client
}

// redisCallOK 判断 Redis 操作是否应该计为成功。
func redisCallOK(err error) bool {
	return err == nil ||
		errors.Is(err, redis.Nil) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded)
}

// execRedis 统一执行 Redis 操作，并经过熔断器保护。
func execRedis[T any](r *RedisCache, op string, fn func() (T, error)) (T, error) {
	var zero T

	if r == nil || r.client == nil {
		return zero, NewCacheError(
			ErrorTypeNotInitialized,
			"redis client is not initialized",
			WithOp(op),
		)
	}

	if r.breaker == nil {
		return zero, NewCacheError(
			ErrorTypeNotInitialized,
			"redis circuit breaker is not initialized",
			WithOp(op),
		)
	}

	result, err := r.breaker.Execute(func() (any, error) {
		return fn()
	})
	if err != nil {
		return zero, WrapError(
			err,
			ErrorTypeOperation,
			"redis operation failed",
			WithOp(op),
		)
	}

	value, ok := result.(T)
	if !ok {
		return zero, NewCacheError(
			ErrorTypeOperation,
			"unexpected redis result type",
			WithOp(op),
			WithError(fmt.Errorf(
				"expected %T but got %T",
				zero,
				result,
			)),
		)
	}

	return value, nil
}

// Ping 检查 Redis 连接。
func (r *RedisCache) Ping(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	_, err := execRedis(r, PingFunc, func() (struct{}, error) {
		return struct{}{}, r.client.Ping(ctx).Err()
	})

	return err
}

// Set 设置缓存。
func (r *RedisCache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	_, err := execRedis(r, SetFunc, func() (struct{}, error) {
		return struct{}{}, r.client.Set(
			ctx,
			key,
			value,
			expiration,
		).Err()
	})

	return err
}

// Get 获取缓存。
//
// 键不存在时返回 nil, nil。
func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	value, err := execRedis(r, GetFunc, func() (string, error) {
		return r.client.Get(ctx, key).Result()
	})

	if errors.Is(err, redis.Nil) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return []byte(value), nil
}

// Delete 删除缓存。
func (r *RedisCache) Delete(ctx context.Context, key string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	_, err := execRedis(r, DeleteFunc, func() (int64, error) {
		return r.client.Del(ctx, key).Result()
	})

	return err
}

// Exists 判断缓存是否存在。
func (r *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}

	count, err := execRedis(r, ExistsFunc, func() (int64, error) {
		return r.client.Exists(ctx, key).Result()
	})
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// Incr 增加整数值。
func (r *RedisCache) Incr(ctx context.Context, key string, delta int64) (int64, error) {
	if err := checkContext(ctx); err != nil {
		return 0, err
	}

	return execRedis(r, IncrFunc, func() (int64, error) {
		return r.client.IncrBy(ctx, key, delta).Result()
	})
}

// Decr 减少整数值。
func (r *RedisCache) Decr(ctx context.Context, key string, delta int64) (int64, error) {
	if err := checkContext(ctx); err != nil {
		return 0, err
	}

	return execRedis(r, DecrFunc, func() (int64, error) {
		return r.client.DecrBy(ctx, key, delta).Result()
	})
}

// SetNX 仅在键不存在时设置缓存。
func (r *RedisCache) SetNX(ctx context.Context, key string, value []byte, expiration time.Duration) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}

	return execRedis(r, SetNXFunc, func() (bool, error) {
		return r.client.SetNX(
			ctx,
			key,
			value,
			expiration,
		).Result()
	})
}

// Expire 更新缓存过期时间。
func (r *RedisCache) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}

	return execRedis(r, ExpireFunc, func() (bool, error) {
		return r.client.Expire(ctx, key, expiration).Result()
	})
}

// MSet 批量设置缓存。
//
// 使用 Pipeline 减少网络往返次数。
// Pipeline 不保证事务原子性。
func (r *RedisCache) MSet(ctx context.Context, values map[string][]byte, expiration time.Duration) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	if len(values) == 0 {
		return nil
	}

	_, err := execRedis(r, MSetFunc, func() (struct{}, error) {
		pipe := r.client.Pipeline()

		for key, value := range values {
			pipe.Set(ctx, key, value, expiration)
		}

		_, execErr := pipe.Exec(ctx)
		if execErr != nil {
			return struct{}{}, execErr
		}

		return struct{}{}, nil
	})

	return err
}

// MGet 批量获取缓存。
//
// 使用 Pipeline GET，兼容 Redis Cluster 跨 Slot 查询。
// 不存在的键不会出现在返回结果中。
func (r *RedisCache) MGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	result := make(map[string][]byte, len(keys))

	if len(keys) == 0 {
		return result, nil
	}

	return execRedis(r, MGetFunc, func() (map[string][]byte, error) {
		pipe := r.client.Pipeline()

		commands := make(map[string]*redis.StringCmd, len(keys))

		for _, key := range keys {
			if _, exists := commands[key]; exists {
				continue
			}

			commands[key] = pipe.Get(ctx, key)
		}

		_, execErr := pipe.Exec(ctx)

		if execErr != nil && !errors.Is(execErr, redis.Nil) {
			return nil, execErr
		}

		for key, command := range commands {
			value, err := command.Result()

			if errors.Is(err, redis.Nil) {
				continue
			}

			if err != nil {
				return nil, err
			}

			result[key] = []byte(value)
		}

		return result, nil
	})
}

// Flush 清空当前 Redis DB。
//
// 注意：Redis Cluster 的 DB 通常固定为 0，且 FlushDB 是高风险操作。
func (r *RedisCache) Flush(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	_, err := execRedis(r, FlushFunc, func() (struct{}, error) {
		return struct{}{}, r.client.FlushDB(ctx).Err()
	})

	return err
}

// Keys 获取匹配模式的缓存键。
//
// 使用 SCAN，避免 KEYS 命令阻塞 Redis。
func (r *RedisCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	return r.KeysWithCount(ctx, pattern, defaultRedisScanCount)
}

// KeysWithCount 使用 SCAN 获取匹配的缓存键。
//
// 对 Redis Cluster 遍历所有 Master 节点。
// SCAN 不是一致性快照，扫描期间发生变化时结果可能存在重复或遗漏。
func (r *RedisCache) KeysWithCount(ctx context.Context, pattern string, count int64) ([]string, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	pattern = scanPattern(pattern)
	if count <= 0 {
		count = defaultRedisScanCount
	}

	if count > maxRedisScanCount {
		count = maxRedisScanCount
	}

	return execRedis(r, KeysFunc, func() ([]string, error) {
		unique := make(map[string]struct{})

		addKeys := func(client redis.UniversalClient) error {
			var cursor uint64

			for {
				keys, nextCursor, err := client.Scan(
					ctx,
					cursor,
					pattern,
					count,
				).Result()

				if err != nil {
					return err
				}

				for _, key := range keys {
					unique[key] = struct{}{}
				}

				if nextCursor == 0 {
					break
				}

				cursor = nextCursor
			}

			return nil
		}

		// Redis Cluster 需要扫描所有 Master。
		if cluster, ok := r.client.(interface {
			ForEachMaster(
				context.Context,
				func(context.Context, *redis.Client) error,
			) error
		}); ok {
			err := cluster.ForEachMaster(
				ctx,
				func(_ context.Context, client *redis.Client) error {
					return addKeys(client)
				},
			)

			if err != nil {
				return nil, err
			}
		} else {
			if err := addKeys(r.client); err != nil {
				return nil, err
			}
		}

		result := make([]string, 0, len(unique))

		for key := range unique {
			result = append(result, key)
		}

		sort.Strings(result)

		return result, nil
	})
}

// Eval 执行 Lua 脚本。
func (r *RedisCache) Eval(ctx context.Context, script string, keys []string, args ...any) (any, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	return execRedis(r, EvalFunc, func() (any, error) {
		return r.client.Eval(ctx, script, keys, args...).Result()
	})
}

// Close 关闭 Redis 连接。可重复调用。
func (r *RedisCache) Close() error {
	if r == nil || r.client == nil {
		return nil
	}
	r.once.Do(func() {
		r.closeErr = r.client.Close()
	})
	return r.closeErr
}
