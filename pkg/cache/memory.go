package cache

import (
	"context"
	"errors"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"
)

const (
	// DefaultJanitorInterval 默认过期数据清理间隔。
	DefaultJanitorInterval = time.Minute
)

var (
	ErrCacheClosed = errors.New("in-memory cache is closed")
)

// InMemoryCache 是线程安全的内存缓存实现。
//
// 特性：
//   - 读写线程安全
//   - 自动过期
//   - 后台定期清理过期数据
//   - 批量操作使用单次加锁
//   - Close 可重复调用
type InMemoryCache struct {
	mu              sync.RWMutex          // 读写锁，保护缓存数据的访问和修改
	items           map[string]cacheEntry // 缓存数据，键为字符串，值为缓存条目
	quit            chan struct{}         // 退出通道，用于通知后台清理器退出
	wg              sync.WaitGroup        // 等待组，用于等待后台清理器退出
	closeOnce       sync.Once             // 关闭一次，用于确保 Close 方法只能被调用一次
	janitorInterval time.Duration         // 清理间隔
	closed          bool                  // 是否已关闭
}

// cacheEntry 缓存条目，键为字符串，值为缓存条目
type cacheEntry struct {
	value      []byte    // 缓存值
	expiration time.Time // 过期时间
}

// NewInMemoryCache 创建默认配置的内存缓存。
func NewInMemoryCache() *InMemoryCache {
	return NewInMemoryCacheWithInterval(DefaultJanitorInterval)
}

// NewInMemoryCacheWithInterval 创建指定清理间隔的内存缓存。
func NewInMemoryCacheWithInterval(interval time.Duration) *InMemoryCache {
	if interval <= 0 {
		interval = DefaultJanitorInterval
	}

	c := &InMemoryCache{
		items:           make(map[string]cacheEntry),
		quit:            make(chan struct{}),
		janitorInterval: interval,
	}

	c.wg.Add(1)
	go c.startJanitor()

	return c
}

// SupportsPattern 表示内存缓存不具备 Redis SCAN 那样的原生高效模式扫描能力。
func (*InMemoryCache) SupportsPattern() bool {
	return false
}

// startJanitor 启动后台清理器。
func (c *InMemoryCache) startJanitor() {
	defer c.wg.Done()

	ticker := time.NewTicker(c.janitorInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.deleteExpired()
		case <-c.quit:
			return
		}
	}
}

// deleteExpired 清理过期缓存。
func (c *InMemoryCache) deleteExpired() {
	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	for key, entry := range c.items {
		if entry.expired(now) {
			delete(c.items, key)
		}
	}
}

// expired 判断缓存是否过期。
func (e cacheEntry) expired(now time.Time) bool {
	return !e.expiration.IsZero() && !now.Before(e.expiration)
}

// cloneBytes 复制字节切片，避免外部修改缓存内容，如果值为 nil，则返回 nil。
func cloneBytes(value []byte) []byte {
	if value == nil {
		return nil
	}

	return append([]byte(nil), value...)
}

// expirationTime 计算过期时间，如果过期时间小于等于 0，则返回空时间。
func expirationTime(expiration time.Duration) time.Time {
	if expiration <= 0 {
		return time.Time{}
	}

	return time.Now().Add(expiration)
}

// checkContext 检查上下文，上下文不能为 nil。
func checkContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}

	return ctx.Err()
}

// checkClosedLocked 检查缓存是否已关闭，调用时必须持有锁。
// 调用时必须持有锁。
func (c *InMemoryCache) checkClosedLocked() error {
	if c.closed {
		return ErrCacheClosed
	}

	return nil
}

// getLocked 获取缓存条目，调用时必须持有锁。
// 调用时必须持有锁。
func (c *InMemoryCache) getLocked(key string, now time.Time) ([]byte, bool) {
	entry, ok := c.items[key]
	if !ok {
		return nil, false
	}

	if entry.expired(now) {
		delete(c.items, key)
		return nil, false
	}

	return entry.value, true
}

// Ping 检查缓存是否连接成功。
func (c *InMemoryCache) Ping(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.checkClosedLocked()
}

// Set 设置缓存。
func (c *InMemoryCache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return err
	}

	c.items[key] = cacheEntry{
		value:      cloneBytes(value),
		expiration: expirationTime(expiration),
	}

	return nil
}

// Get 获取缓存。
//
// 键不存在或已经过期时返回 nil, nil。
func (c *InMemoryCache) Get(ctx context.Context, key string) ([]byte, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	now := time.Now()

	c.mu.RLock()

	if err := c.checkClosedLocked(); err != nil {
		c.mu.RUnlock()
		return nil, err
	}

	entry, ok := c.items[key]

	if !ok {
		c.mu.RUnlock()
		return nil, nil
	}

	if !entry.expired(now) {
		value := cloneBytes(entry.value)
		c.mu.RUnlock()
		return value, nil
	}

	c.mu.RUnlock()

	// 延迟删除过期数据。
	c.mu.Lock()
	defer c.mu.Unlock()

	// 二次检查，避免删除其他 goroutine 刚刚更新的值。
	current, exists := c.items[key]
	if exists && current.expired(time.Now()) {
		delete(c.items, key)
	}

	return nil, nil
}

// Delete 删除缓存。
func (c *InMemoryCache) Delete(ctx context.Context, key string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return err
	}

	delete(c.items, key)

	return nil
}

// Exists 判断缓存是否存在。
func (c *InMemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}

	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return false, err
	}

	_, exists := c.getLocked(key, now)

	return exists, nil
}

// Incr 原子增加整数值。
func (c *InMemoryCache) Incr(ctx context.Context, key string, delta int64) (int64, error) {
	if err := checkContext(ctx); err != nil {
		return 0, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return 0, err
	}

	now := time.Now()

	var current int64
	entry, exists := c.items[key]

	if exists {
		if entry.expired(now) {
			delete(c.items, key)
		} else {
			value, err := strconv.ParseInt(string(entry.value), 10, 64)
			if err != nil {
				return 0, WrapError(
					err,
					ErrorTypeOperation,
					"value is not an integer",
					WithKey(key),
					WithOp(IncrFunc),
				)
			}

			current = value
		}
	}

	// 检查整数溢出。
	if (delta > 0 && current > math.MaxInt64-delta) ||
		(delta < 0 && current < math.MinInt64-delta) {
		return 0, NewCacheError(
			ErrorTypeOperation,
			"integer overflow",
			WithKey(key),
			WithOp(IncrFunc),
		)
	}

	current += delta

	// 保留原有过期时间。
	var expiration time.Time
	if exists && !entry.expired(now) {
		expiration = entry.expiration
	}

	c.items[key] = cacheEntry{
		value:      []byte(strconv.FormatInt(current, 10)),
		expiration: expiration,
	}

	return current, nil
}

// Decr 原子减少整数值。
func (c *InMemoryCache) Decr(ctx context.Context, key string, delta int64) (int64, error) {
	if delta == math.MinInt64 {
		// -MinInt64 无法表示为 int64。
		if err := checkContext(ctx); err != nil {
			return 0, err
		}

		c.mu.Lock()
		defer c.mu.Unlock()

		if err := c.checkClosedLocked(); err != nil {
			return 0, err
		}

		now := time.Now()

		var current int64
		entry, exists := c.items[key]

		if exists {
			if entry.expired(now) {
				delete(c.items, key)
			} else {
				value, err := strconv.ParseInt(string(entry.value), 10, 64)
				if err != nil {
					return 0, WrapError(
						err,
						ErrorTypeOperation,
						"value is not an integer",
						WithKey(key),
						WithOp(DecrFunc),
					)
				}
				current = value
			}
		}

		if current >= 0 {
			return 0, NewCacheError(
				ErrorTypeOperation,
				"integer overflow",
				WithKey(key),
				WithOp(DecrFunc),
			)
		}

		result := current - math.MinInt64

		var expiration time.Time
		if exists && !entry.expired(now) {
			expiration = entry.expiration
		}

		c.items[key] = cacheEntry{
			value:      []byte(strconv.FormatInt(result, 10)),
			expiration: expiration,
		}

		return result, nil
	}

	return c.Incr(ctx, key, -delta)
}

// SetNX 仅在键不存在或已过期时设置缓存。
func (c *InMemoryCache) SetNX(ctx context.Context, key string, value []byte, expiration time.Duration) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}

	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return false, err
	}

	if entry, exists := c.items[key]; exists {
		if !entry.expired(now) {
			return false, nil
		}

		delete(c.items, key)
	}

	c.items[key] = cacheEntry{
		value:      cloneBytes(value),
		expiration: expirationTime(expiration),
	}

	return true, nil
}

// Expire 更新缓存过期时间。
//
// expiration <= 0 表示永不过期。
func (c *InMemoryCache) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}

	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return false, err
	}

	entry, exists := c.items[key]
	if !exists {
		return false, nil
	}

	if entry.expired(now) {
		delete(c.items, key)
		return false, nil
	}

	entry.expiration = expirationTime(expiration)
	c.items[key] = entry

	return true, nil
}

// MSet 批量设置缓存。
//
// 所有键值在同一次加锁中完成，避免多次锁竞争。
func (c *InMemoryCache) MSet(ctx context.Context, values map[string][]byte, expiration time.Duration) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	if len(values) == 0 {
		return nil
	}

	exp := expirationTime(expiration)

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return err
	}

	for key, value := range values {
		c.items[key] = cacheEntry{
			value:      cloneBytes(value),
			expiration: exp,
		}
	}

	return nil
}

// MGet 批量获取缓存。
func (c *InMemoryCache) MGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	result := make(map[string][]byte, len(keys))
	if len(keys) == 0 {
		return result, nil
	}

	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return nil, err
	}

	for _, key := range keys {
		value, exists := c.getLocked(key, now)
		if !exists {
			continue
		}

		result[key] = cloneBytes(value)
	}

	return result, nil
}

// Flush 清空全部缓存。
func (c *InMemoryCache) Flush(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return err
	}

	clear(c.items)

	return nil
}

// Keys 根据前缀获取缓存键。
//
// 「含 * ? [ \ 时按 Redis glob 语义匹配，否则保持原有的前缀匹配」
func (c *InMemoryCache) Keys(ctx context.Context, prefix string) ([]string, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.checkClosedLocked(); err != nil {
		return nil, err
	}

	keys := make([]string, 0)

	for key, entry := range c.items {
		if entry.expired(now) {
			delete(c.items, key)
			continue
		}

		if matchKey(prefix, key) {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	return keys, nil
}

// Eval 内存缓存不支持 Lua。
func (c *InMemoryCache) Eval(ctx context.Context, script string, keys []string, args ...any) (any, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	return nil, NewCacheError(
		ErrorTypeNotSupported,
		"eval is not supported in in-memory cache",
		WithOp(EvalFunc),
	)
}

// Close 关闭内存缓存。
func (c *InMemoryCache) Close() error {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		close(c.quit)
		c.mu.Unlock()

		c.wg.Wait()
	})

	return nil
}
