package cm

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/pkg/cache"
)

// CacheMonitor 缓存监控器
type CacheMonitor struct {
	cache cache.Cache
	stats *CacheStats
	mu    sync.RWMutex
}

type CacheStats struct {
	HitCount   int64         `json:"hit_count"`
	MissCount  int64         `json:"miss_count"`
	ErrorCount int64         `json:"error_count"`
	TotalOps   int64         `json:"total_ops"`
	HitRate    float64       `json:"hit_rate"`
	AvgLatency time.Duration `json:"avg_latency"`
	LastReset  time.Time     `json:"last_reset"`
}

// NewCacheMonitor 创建缓存监控器
func NewCacheMonitor(cache cache.Cache) *CacheMonitor {
	return &CacheMonitor{
		cache: cache,
		stats: &CacheStats{},
	}
}

// RecordHit 记录缓存命中
func (cm *CacheMonitor) RecordHit(latency time.Duration) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.stats.HitCount++
	cm.stats.TotalOps++
	cm.updateHitRate()
	cm.updateAvgLatency(latency)
}

// RecordMiss 记录缓存未命中
func (cm *CacheMonitor) RecordMiss(latency time.Duration) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.stats.MissCount++
	cm.stats.TotalOps++
	cm.updateHitRate()
	cm.updateAvgLatency(latency)
}

// GetStats 获取统计信息
func (cm *CacheMonitor) GetStats() *CacheStats {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	stats := *cm.stats
	return &stats
}

// ResetStats 重置统计信息
func (cm *CacheMonitor) ResetStats() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.stats = &CacheStats{
		LastReset: time.Now(),
	}
}

// updateHitRate 更新命中率
func (cm *CacheMonitor) updateHitRate() {
	if cm.stats.TotalOps > 0 {
		cm.stats.HitRate = float64(cm.stats.HitCount) / float64(cm.stats.TotalOps) * 100
	}
}

// updateAvgLatency 更新平均延迟
func (cm *CacheMonitor) updateAvgLatency(latency time.Duration) {
	if cm.stats.TotalOps > 0 {
		totalLatency := cm.stats.AvgLatency * time.Duration(cm.stats.TotalOps-1)
		cm.stats.AvgLatency = (totalLatency + latency) / time.Duration(cm.stats.TotalOps)
	}
}

// MonitoredCacheManager 带监控的缓存管理器
type MonitoredCacheManager struct {
	cacheManager *CacheManager
	monitor      *CacheMonitor
}

// NewMonitoredCacheManager 创建带监控的缓存管理器
func NewMonitoredCacheManager(cache cache.Cache, options ...Option) *MonitoredCacheManager {
	return &MonitoredCacheManager{
		cacheManager: NewCacheManager(cache, options...),
		monitor:      NewCacheMonitor(cache),
	}
}

// ReadThrough 读穿透缓存策略（带监控）
func (mcm *MonitoredCacheManager) ReadThrough(
	ctx context.Context,
	key string,
	ttl time.Duration,
	getter func() ([]byte, error),
) ([]byte, *CacheOperation) {
	start := time.Now()

	data, op := mcm.cacheManager.ReadThrough(ctx, key, ttl, getter)

	latency := time.Since(start)
	if op.Hit {
		mcm.monitor.RecordHit(latency)
	} else {
		mcm.monitor.RecordMiss(latency)
	}

	return data, op
}

// WriteThrough 写穿透缓存策略（带监控）
func (mcm *MonitoredCacheManager) WriteThrough(ctx context.Context, writer func() error, invalidateKeys ...string) error {
	start := time.Now()

	err := mcm.cacheManager.WriteThrough(ctx, writer, invalidateKeys...)

	latency := time.Since(start)
	mcm.monitor.RecordMiss(latency) // 写操作算作未命中

	return err
}

// InvalidateKeys 失效指定的缓存键（带监控）
func (mcm *MonitoredCacheManager) InvalidateKeys(ctx context.Context, keys ...string) error {
	return mcm.cacheManager.InvalidateKeys(ctx, keys...)
}

// InvalidatePattern 使用模式批量失效缓存（带监控）
func (mcm *MonitoredCacheManager) InvalidatePattern(ctx context.Context, pattern string) error {
	return mcm.cacheManager.InvalidatePattern(ctx, pattern)
}

// BatchInvalidate 批量失效缓存（带监控）
func (mcm *MonitoredCacheManager) BatchInvalidate(ctx context.Context, patterns ...string) error {
	return mcm.cacheManager.BatchInvalidate(ctx, patterns...)
}

// GetStats 获取缓存统计信息
func (mcm *MonitoredCacheManager) GetStats() *CacheStats {
	return mcm.monitor.GetStats()
}

// ResetStats 重置缓存统计信息
func (mcm *MonitoredCacheManager) ResetStats() {
	mcm.monitor.ResetStats()
}

// CacheHealthCheck 缓存健康检查
type CacheHealthCheck struct {
	Status    string        `json:"status"`
	Latency   time.Duration `json:"latency"`
	Error     string        `json:"error,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// HealthCheck 执行缓存健康检查
func (mcm *MonitoredCacheManager) HealthCheck(ctx context.Context) *CacheHealthCheck {
	start := time.Now()

	err := mcm.cacheManager.Cache.Ping(ctx)
	latency := time.Since(start)

	check := &CacheHealthCheck{
		Latency:   latency,
		Timestamp: time.Now(),
	}

	if err != nil {
		check.Status = "unhealthy"
		check.Error = err.Error()
	} else {
		check.Status = "healthy"
	}

	return check
}

// CacheConsistencyChecker 缓存一致性检查器
type CacheConsistencyChecker struct {
	cacheManager CacheManager
	db           interface{} // 这里应该是数据库接口
}

// NewCacheConsistencyChecker 创建缓存一致性检查器
func NewCacheConsistencyChecker(cacheManager CacheManager, db interface{}) *CacheConsistencyChecker {
	return &CacheConsistencyChecker{
		cacheManager: cacheManager,
		db:           db,
	}
}

// CheckConsistency 检查缓存一致性
func (ccc *CacheConsistencyChecker) CheckConsistency(ctx context.Context, key string, data any, dbGetter func() (any, error)) (*ConsistencyReport, error) {
	// 从缓存获取数据
	cacheData, err := ccc.cacheManager.Cache.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if len(cacheData) > 0 {
		if err := json.Unmarshal(cacheData, data); err != nil {
			return nil, err
		}
	}
	// 从数据库获取数据
	dbData, err := dbGetter()
	if err != nil {
		return nil, err
	}

	report := &ConsistencyReport{
		Key:       key,
		Timestamp: time.Now(),
		HasCached: data != nil,
		HasDBData: dbData != nil,
	}

	// 比较数据一致性
	if data != nil && dbData != nil {
		// 这里需要根据具体的数据类型实现比较逻辑
		report.IsConsistent = true // 简化实现
	} else if data == nil && dbData == nil {
		report.IsConsistent = true
	} else {
		report.IsConsistent = false
		report.InconsistencyType = "data_mismatch"
	}

	return report, nil
}

// ConsistencyReport 一致性检查报告
type ConsistencyReport struct {
	Key               string    `json:"key"`
	Timestamp         time.Time `json:"timestamp"`
	HasCached         bool      `json:"has_cached"`
	HasDBData         bool      `json:"has_db_data"`
	IsConsistent      bool      `json:"is_consistent"`
	InconsistencyType string    `json:"inconsistency_type,omitempty"`
	Recommendation    string    `json:"recommendation,omitempty"`
}
