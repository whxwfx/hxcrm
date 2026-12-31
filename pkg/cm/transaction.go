package cm

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/cache"
	"gorm.io/gorm"
)

// TxCacheManager 事务感知的缓存管理器
type TxCacheManager struct {
	cacheManager *CacheManager //缓存管理器
}

type txKey struct{}
type pendingKeysKey struct{}     // context key for pendingKeys
type commitCallbacksKey struct{} // context key for commit callbacks
type txFn func(txCtx context.Context) error
type getterFn func() ([]byte, error)
type commitFn func(commitCtx context.Context) error

// NewTxCacheManager 使用配置创建事务感知的缓存管理器
func NewTxCacheManager(cache cache.Cache, options ...Option) *TxCacheManager {
	return &TxCacheManager{
		cacheManager: NewCacheManager(cache, options...),
	}
}

// ReadThrough 读穿透缓存策略（事务感知）
func (tcm *TxCacheManager) ReadThrough(
	ctx context.Context,
	key string,
	ttl time.Duration,
	getter getterFn,
) ([]byte, *CacheOperation) {
	// 检查是否在事务中
	if tcm.isInTransaction(ctx) {
		return tcm.readThroughTransaction(ctx, key, getter)
	}
	return tcm.cacheManager.ReadThrough(ctx, key, ttl, getter)
}

// readThroughTransaction 事务中的读穿透缓存
func (tcm *TxCacheManager) readThroughTransaction(ctx context.Context, key string, getter getterFn) ([]byte, *CacheOperation) {
	// 在事务中，先尝试从缓存读取
	data, err := tcm.cacheManager.Cache.Get(ctx, key)
	if err == nil && len(data) > 0 {
		return data, &CacheOperation{Hit: true, Key: key}
	}

	// 缓存未命中，从数据库获取
	// 在事务中，不写入缓存，直接返回数据库结果
	// 缓存会在事务提交后通过失效机制处理
	dbData, err := getter()
	if err != nil {
		return nil, &CacheOperation{Hit: false, Key: key, Error: err}
	}

	return dbData, &CacheOperation{Hit: false, Key: key}
}

// WriteThrough 写穿透缓存策略（事务感知）
func (tcm *TxCacheManager) WriteThrough(ctx context.Context, writer func() error, invalidateKeys ...string) error {
	// 检查是否在事务中
	if tcm.isInTransaction(ctx) {
		return tcm.writeThroughTransaction(ctx, writer, invalidateKeys...)
	}
	return tcm.cacheManager.WriteThrough(ctx, writer, invalidateKeys...)
}

// writeThroughTransaction 事务中的写穿透缓存
func (tcm *TxCacheManager) writeThroughTransaction(ctx context.Context, writer func() error, invalidateKeys ...string) error {
	// 执行写操作
	if err := writer(); err != nil {
		return err
	}

	// 添加待失效的缓存键
	tcm.addPendingKeys(ctx, invalidateKeys...)
	return nil
}

// InvalidateKeys 失效指定的缓存键（事务感知）
func (tcm *TxCacheManager) InvalidateKeys(ctx context.Context, keys ...string) error {
	if tcm.isInTransaction(ctx) {
		return tcm.invalidateKeysTransaction(ctx, keys...)
	}
	return tcm.cacheManager.InvalidateKeys(ctx, keys...)
}

// invalidateKeysTransaction 事务中的失效缓存键
func (tcm *TxCacheManager) invalidateKeysTransaction(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	tcm.addPendingKeys(ctx, keys...)
	return nil
}

// InvalidatePattern 使用模式批量失效前缀缓存（事务感知）
func (tcm *TxCacheManager) InvalidatePattern(ctx context.Context, pattern string) error {
	if tcm.isInTransaction(ctx) {
		return tcm.invalidatePatternTransaction(ctx, pattern)
	}
	return tcm.cacheManager.InvalidatePattern(ctx, pattern)
}

// invalidatePatternTransaction 事务中的模式批量失效前缀缓存
func (tcm *TxCacheManager) invalidatePatternTransaction(ctx context.Context, pattern string) error {
	keys, err := tcm.cacheManager.Cache.Keys(ctx, pattern)
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
	}

	tcm.addPendingKeys(ctx, keys...)
	return nil
}

// BatchInvalidate 批量失效前缀缓存（事务感知）
func (tcm *TxCacheManager) BatchInvalidate(ctx context.Context, patterns ...string) error {
	if tcm.isInTransaction(ctx) {
		return tcm.batchInvalidateTransaction(ctx, patterns...)
	}
	return tcm.cacheManager.BatchInvalidate(ctx, patterns...)
}

// batchInvalidateTransaction 事务中的批量失效前缀缓存
func (tcm *TxCacheManager) batchInvalidateTransaction(ctx context.Context, patterns ...string) error {
	if len(patterns) == 0 {
		return nil
	}

	var allKeys []string
	for _, pattern := range patterns {
		keys, err := tcm.cacheManager.Cache.Keys(ctx, pattern)
		if err != nil {
			return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
		}
		allKeys = append(allKeys, keys...)
	}

	tcm.addPendingKeys(ctx, allKeys...)
	return nil
}

// CommitTransaction 提交事务，执行所有待处理的缓存失效操作
func (tcm *TxCacheManager) CommitTransaction(ctx context.Context) error {
	// 收集当前事务的待处理键
	keys := tcm.collectPendingKeys(ctx)
	if len(keys) == 0 {
		return nil
	}

	// 批量删除操作，提高性能
	return tcm.batchDeleteKeys(ctx, keys)
}

// batchDeleteKeys 批量删除缓存键
func (tcm *TxCacheManager) batchDeleteKeys(ctx context.Context, keys []string) error {
	const batchSize = 100
	var errs []error

	for i := 0; i < len(keys); i += batchSize {
		end := min(i+batchSize, len(keys))

		batch := keys[i:end]
		for _, key := range batch {
			if err := tcm.cacheManager.Cache.Delete(ctx, key); err != nil {
				errs = append(errs, fmt.Errorf("failed to delete key %s: %w", key, err))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("some cache keys failed to delete during transaction commit: %v", errs)
	}

	return nil
}

// RollbackTransaction 回滚事务，清空待处理的缓存失效操作
func (tcm *TxCacheManager) RollbackTransaction(ctx context.Context) error {
	tcm.clearPendingKeys(ctx)
	return nil
}

// isInTransaction 检查是否在事务中
func (tcm *TxCacheManager) isInTransaction(ctx context.Context) bool {
	_, ok := ctx.Value(txKey{}).(*gorm.DB)
	return ok
}

// GetTransactionDB 从 context 中获取事务 DB，如果没有则返回 nil
func (tcm *TxCacheManager) GetTransactionDB(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return nil
}

// GetDBFromContext 从 context 中获取事务 DB，如果没有则使用普通 DB
// 这个方法用于在 repository 中获取正确的 DB 实例（支持事务传播）
func (tcm *TxCacheManager) GetDBFromContext(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx := tcm.GetTransactionDB(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return db.WithContext(ctx)
}

// getPendingKeys 从 context 中获取或创建 pendingKeys
func (tcm *TxCacheManager) getPendingKeys(ctx context.Context) *sync.Map {
	if keys, ok := ctx.Value(pendingKeysKey{}).(*sync.Map); ok {
		return keys
	}
	// 如果 context 中没有，创建一个新的（不应该发生，但防御性编程）
	keys := &sync.Map{}
	return keys
}

// addPendingKeys 安全添加待失效缓存键
func (tcm *TxCacheManager) addPendingKeys(ctx context.Context, keys ...string) {
	if len(keys) == 0 {
		return
	}

	pendingKeys := tcm.getPendingKeys(ctx)
	for _, key := range keys {
		pendingKeys.Store(key, struct{}{})
	}
}

// collectPendingKeys 收集当前事务的待处理键并清空
func (tcm *TxCacheManager) collectPendingKeys(ctx context.Context) []string {
	pendingKeys := tcm.getPendingKeys(ctx)
	var keys []string
	pendingKeys.Range(func(key, value any) bool {
		if keyStr, ok := key.(string); ok {
			keys = append(keys, keyStr)
		}
		return true
	})

	// 清空当前事务的 pendingKeys
	tcm.clearPendingKeys(ctx)

	return keys
}

// clearPendingKeys 清空当前事务的待处理键
func (tcm *TxCacheManager) clearPendingKeys(ctx context.Context) {
	// 重新创建一个空的 sync.Map（无法直接清空 sync.Map，所以重新创建）
	// 注意：这不会影响 context 中的值，因为 context 是不可变的
	// 但因为我们只在事务提交/回滚时调用，所以这是安全的
	pendingKeys := tcm.getPendingKeys(ctx)
	pendingKeys.Range(func(key, value any) bool {
		pendingKeys.Delete(key)
		return true
	})
}

// OnCommit 注册一个在事务提交后执行的回调
func (tcm *TxCacheManager) OnCommit(ctx context.Context, fn commitFn) {
	callbacks := tcm.getCommitCallbacks(ctx)
	if callbacks == nil {
		return // 不在事务中，忽略
	}
	*callbacks = append(*callbacks, fn)
}

// getCommitCallbacks 从 context 中获取 commit callbacks
func (tcm *TxCacheManager) getCommitCallbacks(ctx context.Context) *[]commitFn {
	if callbacks, ok := ctx.Value(commitCallbacksKey{}).(*[]commitFn); ok {
		return callbacks
	}
	return nil
}

// WithTransaction 使用事务执行操作
// 如果 context 中已有事务，则加入现有事务；否则创建新事务
func (tcm *TxCacheManager) WithTransaction(ctx context.Context, db *gorm.DB, fn txFn) error {
	// 检查是否已有事务
	if existingTx := tcm.GetTransactionDB(ctx); existingTx != nil {
		// 加入现有事务，不创建新事务
		// 嵌套事务共享外层的 pendingKeys 和 commitCallbacks（通过 context 传播）
		// 注意：如果外部事务回滚，这里的操作也会回滚
		return fn(ctx)
	}

	// 创建新事务
	tx := db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// 为每个事务创建独立的 pendingKeys 和 commitCallbacks
	pendingKeys := &sync.Map{}
	commitCallbacks := []commitFn{}
	txCtx := context.WithValue(ctx, txKey{}, tx)
	txCtx = context.WithValue(txCtx, pendingKeysKey{}, pendingKeys)
	txCtx = context.WithValue(txCtx, commitCallbacksKey{}, &commitCallbacks)

	// 使用 defer 确保资源清理
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			_ = tcm.RollbackTransaction(txCtx)
			panic(r) // 重新抛出 panic
		}
	}()

	// 执行事务操作
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback()
		_ = tcm.RollbackTransaction(txCtx)
		return err
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		_ = tcm.RollbackTransaction(txCtx)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// 执行提交后的回调
	commitCtx := context.Background() // 使用新的 context，因为事务已经提交
	if callbacks := tcm.getCommitCallbacks(txCtx); callbacks != nil {
		for _, callback := range *callbacks {
			if err := callback(commitCtx); err != nil {
				// 记录错误但不影响事务提交
				_ = tcm.CommitTransaction(txCtx)
				return fmt.Errorf("commit callback failed: %w", err)
			}
		}
	}

	return tcm.CommitTransaction(txCtx)
}
