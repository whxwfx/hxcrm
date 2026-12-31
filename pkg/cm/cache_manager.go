package cm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/cache"
	"gorm.io/gorm"
)

// CacheManager 缓存管理器，实现读写分离的缓存机制
type CacheManager struct {
	Cache      cache.Cache
	TTL        time.Duration
	MaxRetries int
	RetryDelay time.Duration
}

// CacheOperation 缓存操作结果
type CacheOperation struct {
	Hit   bool
	Key   string
	Error error
}

// NewCacheManager 使用配置创建缓存管理器
func NewCacheManager(cache cache.Cache, options ...Option) *CacheManager {
	cm := &CacheManager{
		Cache:      cache,
		TTL:        5 * time.Minute,
		MaxRetries: 3,
		RetryDelay: 1 * time.Second,
	}

	for _, option := range options {
		option(cm)
	}

	return cm
}

// WriteThrough 写穿透缓存策略
func (cm *CacheManager) WriteThrough(ctx context.Context, writer func() error, invalidateKeys ...string) error {
	if err := writer(); err != nil {
		return err // 回滚操作会交给调用者处理
	}
	return cm.InvalidateKeys(ctx, invalidateKeys...)
}

// ReadThrough 读穿透缓存策略
func (cm *CacheManager) ReadThrough(
	ctx context.Context,
	key string,
	ttl time.Duration,
	getter func() ([]byte, error),
) ([]byte, *CacheOperation) {
	if ttl == 0 {
		ttl = cm.TTL
	}

	// 读缓存
	data, err := cm.Cache.Get(ctx, key)
	if err == nil {
		if data != nil {
			return data, &CacheOperation{Hit: true, Key: key}
		}
	}

	// 获取数据（带重试）
	dbData, err := cm.getWithRetry(getter)
	if err != nil {
		return nil, &CacheOperation{Hit: false, Key: key, Error: err}
	}

	// 写缓存
	if len(dbData) > 0 {
		_ = cm.Cache.Set(ctx, key, dbData, ttl)
	}

	return dbData, &CacheOperation{Hit: false, Key: key}
}

// getWithRetry 带重试的数据获取
func (cm *CacheManager) getWithRetry(getter func() ([]byte, error)) ([]byte, error) {
	var data []byte
	var err error

	for i := 0; i <= cm.MaxRetries; i++ {
		data, err = getter()
		if err == nil {
			return data, nil
		}

		// gorm.ErrRecordNotFound 不需要重试
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return data, err
		}

		if i < cm.MaxRetries {
			time.Sleep(cm.RetryDelay)
		}
	}

	return data, err
}

// InvalidateKeys 失效指定的缓存键
func (cm *CacheManager) InvalidateKeys(ctx context.Context, keys ...string) error {
	return cm.deleteKeys(ctx, keys)
}

// BatchInvalidate 批量失效指定前缀的缓存键
func (cm *CacheManager) BatchInvalidate(ctx context.Context, patterns ...string) error {
	if len(patterns) == 0 {
		return nil
	}

	var errs []error
	for _, pattern := range patterns {
		if err := cm.InvalidatePattern(ctx, pattern); err != nil {
			errs = append(errs, fmt.Errorf("failed to invalidate pattern %s: %w", pattern, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("some patterns failed to invalidate: %v", errs)
	}
	return nil
}

// InvalidatePattern 失效指定前缀的缓存键
func (cm *CacheManager) InvalidatePattern(ctx context.Context, pattern string) error {
	// 使用接口方法判断，而不是类型判断
	if patternCache, ok := cm.Cache.(cache.PatternCache); ok && patternCache.SupportsPattern() {
		// Redis 等支持高效模式匹配的缓存，直接使用 Keys
		return cm.invalidatePatternByKeys(ctx, pattern)
	}

	// 内存缓存等不支持模式匹配的，使用前缀匹配
	prefix := strings.TrimSuffix(pattern, "*")
	if prefix == pattern {
		// 没有通配符，直接删除
		return cm.Cache.Delete(ctx, pattern)
	}
	return cm.invalidatePatternByKeys(ctx, prefix)
}

// invalidatePatternByKeys 通过模式获取键并失效
func (cm *CacheManager) invalidatePatternByKeys(ctx context.Context, pattern string) error {
	keys, err := cm.Cache.Keys(ctx, pattern)
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
	}
	return cm.deleteKeys(ctx, keys)
}

// deleteKeys 辅助函数，批量删除缓存键
func (cm *CacheManager) deleteKeys(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	var errs []error
	for _, key := range keys {
		if err := cm.Cache.Delete(ctx, key); err != nil {
			errs = append(errs, fmt.Errorf("failed to delete key %s: %w", key, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("some keys failed to delete: %v", errs)
	}
	return nil
}
