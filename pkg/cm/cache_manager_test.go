package cm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// MockCache 用于测试的模拟缓存
type MockCache struct {
	data map[string][]byte
	mu   sync.RWMutex
}

func NewMockCache() *MockCache {
	return &MockCache{
		data: make(map[string][]byte),
	}
}

func (m *MockCache) Ping(ctx context.Context) error {
	return nil
}

func (m *MockCache) Get(ctx context.Context, key string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if val, ok := m.data[key]; ok {
		// 返回副本
		result := make([]byte, len(val))
		copy(result, val)
		return result, nil
	}
	return nil, nil
}

func (m *MockCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 存储副本
	valueCopy := make([]byte, len(value))
	copy(valueCopy, value)
	m.data[key] = valueCopy
	return nil
}

func (m *MockCache) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func (m *MockCache) Exists(ctx context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, exists := m.data[key]
	return exists, nil
}

func (m *MockCache) Incr(ctx context.Context, key string, delta int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var curr int64
	if val, ok := m.data[key]; ok && len(val) > 0 {
		if _, err := fmt.Sscanf(string(val), "%d", &curr); err != nil {
			return 0, fmt.Errorf("value for key '%s' is not an integer", key)
		}
	}
	curr += delta
	m.data[key] = []byte(fmt.Sprintf("%d", curr))
	return curr, nil
}

func (m *MockCache) Decr(ctx context.Context, key string, delta int64) (int64, error) {
	return m.Incr(ctx, key, -delta)
}

func (m *MockCache) SetNX(ctx context.Context, key string, value []byte, expiration time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.data[key]; !exists {
		valueCopy := make([]byte, len(value))
		copy(valueCopy, value)
		m.data[key] = valueCopy
		return true, nil
	}
	return false, nil
}

func (m *MockCache) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	_, exists := m.data[key]
	return exists, nil
}

func (m *MockCache) MSet(ctx context.Context, values map[string][]byte, expiration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range values {
		valueCopy := make([]byte, len(v))
		copy(valueCopy, v)
		m.data[k] = valueCopy
	}
	return nil
}

func (m *MockCache) MGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[string][]byte)
	for _, key := range keys {
		if val, ok := m.data[key]; ok {
			valueCopy := make([]byte, len(val))
			copy(valueCopy, val)
			result[key] = valueCopy
		}
	}
	return result, nil
}

func (m *MockCache) Flush(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make(map[string][]byte)
	return nil
}

func (m *MockCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	var keys []string
	// 如果 pattern 为空，返回所有键
	if pattern == "" {
		for k := range m.data {
			keys = append(keys, k)
		}
		return keys, nil
	}

	// 检查是否是精确匹配
	for k := range m.data {
		if k == pattern {
			keys = append(keys, k)
		} else if strings.HasPrefix(k, pattern) {
			// 支持前缀匹配（用于模式失效）
			keys = append(keys, k)
		}
	}
	return keys, nil
}

func (m *MockCache) Eval(ctx context.Context, script string, keys []string, args ...any) (any, error) {
	return nil, errors.New("not implemented")
}

// SupportsPattern 返回 false，表示 MockCache 使用简单的遍历匹配
func (m *MockCache) SupportsPattern() bool {
	return false
}

func TestReadThrough(t *testing.T) {
	// 创建测试用的缓存管理器
	mockCache := NewMockCache()
	cm := NewCacheManager(mockCache)

	ctx := context.Background()
	key := "test_key"
	ttl := 5 * time.Minute

	t.Run("缓存命中", func(t *testing.T) {
		// 预先设置缓存
		testValue := "cached_value"
		data, _ := json.Marshal(testValue)
		mockCache.Set(ctx, key, data, ttl)

		data, op := cm.ReadThrough(ctx, key, ttl, func() ([]byte, error) {
			dbData, _ := json.Marshal("from_db")
			return dbData, nil
		})

		if !op.Hit {
			t.Errorf("Expected cache hit, got cache miss")
		}
		var result string
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("Failed to unmarshal result: %v", err)
		}
		if result != testValue {
			t.Errorf("Expected %s, got %s", testValue, result)
		}
		if op.Error != nil {
			t.Errorf("Expected no error, got %v", op.Error)
		}
	})

	t.Run("缓存未命中", func(t *testing.T) {
		// 清除缓存
		mockCache.Delete(ctx, key)

		expectedValue := "from_database"
		data, op := cm.ReadThrough(ctx, key, ttl, func() ([]byte, error) {
			return json.Marshal(expectedValue)
		})

		if op.Hit {
			t.Errorf("Expected cache miss, got cache hit")
		}
		var result string
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("Failed to unmarshal result: %v", err)
		}
		if result != expectedValue {
			t.Errorf("Expected %s, got %s", expectedValue, result)
		}
		if op.Error != nil {
			t.Errorf("Expected no error, got %v", op.Error)
		}

		// 验证数据已写入缓存
		cachedData, err := mockCache.Get(ctx, key)
		if err != nil || cachedData == nil {
			t.Errorf("Expected cached value, got error: %v", err)
		}
		var cachedValue string
		if err := json.Unmarshal(cachedData, &cachedValue); err != nil {
			t.Errorf("Failed to unmarshal cached value: %v", err)
		}
		if cachedValue != expectedValue {
			t.Errorf("Expected cached value %s, got %s", expectedValue, cachedValue)
		}
	})

	t.Run("getter 返回错误", func(t *testing.T) {
		// 清除缓存
		mockCache.Delete(ctx, key)

		data, op := cm.ReadThrough(ctx, key, ttl, func() ([]byte, error) {
			return nil, errors.New("database error")
		})

		if op.Error == nil {
			t.Errorf("Expected error, got nil")
		}
		if op.Hit {
			t.Errorf("Expected cache miss on error, got cache hit")
		}
		if data != nil {
			t.Errorf("Expected nil data on error, got %v", data)
		}
	})

	t.Run("不同类型测试", func(t *testing.T) {
		// 测试 int 类型
		intKey := "int_key"
		expectedInt := 42
		data, op := cm.ReadThrough(ctx, intKey, ttl, func() ([]byte, error) {
			return json.Marshal(expectedInt)
		})

		if op.Hit {
			t.Errorf("Expected cache miss for int, got cache hit")
		}
		var result int
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("Failed to unmarshal int: %v", err)
		}
		if result != expectedInt {
			t.Errorf("Expected %d, got %d", expectedInt, result)
		}
	})

	t.Run("使用默认TTL", func(t *testing.T) {
		testKey := "default_ttl_key"
		mockCache.Delete(ctx, testKey)

		data, op := cm.ReadThrough(ctx, testKey, 0, func() ([]byte, error) {
			return json.Marshal("default_ttl_value")
		})

		if op.Error != nil {
			t.Errorf("Expected no error, got %v", op.Error)
		}
		var result string
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("Failed to unmarshal result: %v", err)
		}
		if result != "default_ttl_value" {
			t.Errorf("Expected default_ttl_value, got %s", result)
		}
	})

	t.Run("nil数据", func(t *testing.T) {
		nilKey := "nil_key"
		mockCache.Delete(ctx, nilKey)

		data, op := cm.ReadThrough(ctx, nilKey, ttl, func() ([]byte, error) {
			return nil, nil
		})

		if op.Error != nil {
			t.Errorf("Expected no error for nil data, got %v", op.Error)
		}
		if data != nil {
			t.Errorf("Expected nil data, got %v", data)
		}
	})
}

func TestInvalidateKeys(t *testing.T) {
	mockCache := NewMockCache()
	cm := NewCacheManager(mockCache)
	ctx := context.Background()

	t.Run("单个键失效", func(t *testing.T) {
		key := "test_key_1"
		valueData, _ := json.Marshal("value")
		mockCache.Set(ctx, key, valueData, time.Minute)

		err := cm.InvalidateKeys(ctx, key)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		data, err := mockCache.Get(ctx, key)
		if err == nil && data != nil {
			t.Errorf("Expected key to be deleted, but it still exists")
		}
	})

	t.Run("多个键失效", func(t *testing.T) {
		key1 := "test_key_2"
		key2 := "test_key_3"
		value1Data, _ := json.Marshal("value1")
		value2Data, _ := json.Marshal("value2")
		mockCache.Set(ctx, key1, value1Data, time.Minute)
		mockCache.Set(ctx, key2, value2Data, time.Minute)

		err := cm.InvalidateKeys(ctx, key1, key2)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		data1, err1 := mockCache.Get(ctx, key1)
		if err1 == nil && data1 != nil {
			t.Errorf("Expected key1 to be deleted, but it still exists")
		}
		data2, err2 := mockCache.Get(ctx, key2)
		if err2 == nil && data2 != nil {
			t.Errorf("Expected key2 to be deleted, but it still exists")
		}
	})

	t.Run("空键列表", func(t *testing.T) {
		err := cm.InvalidateKeys(ctx)
		if err != nil {
			t.Errorf("Expected no error for empty keys, got %v", err)
		}
	})

	t.Run("不存在的键", func(t *testing.T) {
		err := cm.InvalidateKeys(ctx, "non_existent_key")
		if err != nil {
			t.Errorf("Expected no error for non-existent key, got %v", err)
		}
	})
}

func TestInvalidatePattern(t *testing.T) {
	mockCache := NewMockCache()
	cm := NewCacheManager(mockCache)
	ctx := context.Background()

	t.Run("模式匹配失效", func(t *testing.T) {
		// 设置多个键
		value1Data, _ := json.Marshal("value1")
		value2Data, _ := json.Marshal("value2")
		value3Data, _ := json.Marshal("value3")
		mockCache.Set(ctx, "user:1", value1Data, time.Minute)
		mockCache.Set(ctx, "user:2", value2Data, time.Minute)
		mockCache.Set(ctx, "order:1", value3Data, time.Minute)

		// 失效所有 user:* 键
		err := cm.InvalidatePattern(ctx, "user:*")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// 验证 user:* 键被删除
		data1, err1 := mockCache.Get(ctx, "user:1")
		if err1 == nil && data1 != nil {
			t.Errorf("Expected user:1 to be deleted, but it still exists")
		}
		data2, err2 := mockCache.Get(ctx, "user:2")
		if err2 == nil && data2 != nil {
			t.Errorf("Expected user:2 to be deleted, but it still exists")
		}

		// 验证其他键仍然存在
		data3, err3 := mockCache.Get(ctx, "order:1")
		if err3 != nil || data3 == nil {
			t.Errorf("Expected order:1 to still exist, but it was deleted")
		}
	})
}

func TestBatchInvalidate(t *testing.T) {
	mockCache := NewMockCache()
	cm := NewCacheManager(mockCache)
	ctx := context.Background()

	t.Run("批量失效多个模式", func(t *testing.T) {
		value1Data, _ := json.Marshal("value1")
		value2Data, _ := json.Marshal("value2")
		value3Data, _ := json.Marshal("value3")
		mockCache.Set(ctx, "user:1", value1Data, time.Minute)
		mockCache.Set(ctx, "order:1", value2Data, time.Minute)
		mockCache.Set(ctx, "product:1", value3Data, time.Minute)

		err := cm.BatchInvalidate(ctx, "user:*", "order:*")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// 验证失效的键
		data1, err1 := mockCache.Get(ctx, "user:1")
		if err1 == nil && data1 != nil {
			t.Errorf("Expected user:1 to be deleted")
		}
		data2, err2 := mockCache.Get(ctx, "order:1")
		if err2 == nil && data2 != nil {
			t.Errorf("Expected order:1 to be deleted")
		}
		// 验证未失效的键
		data3, err3 := mockCache.Get(ctx, "product:1")
		if err3 != nil || data3 == nil {
			t.Errorf("Expected product:1 to still exist")
		}
	})

	t.Run("空模式列表", func(t *testing.T) {
		err := cm.BatchInvalidate(ctx)
		if err != nil {
			t.Errorf("Expected no error for empty patterns, got %v", err)
		}
	})
}

func TestWriteThrough(t *testing.T) {
	mockCache := NewMockCache()
	cm := NewCacheManager(mockCache)
	ctx := context.Background()

	t.Run("写穿透成功", func(t *testing.T) {
		key := "write_key"
		oldValueData, _ := json.Marshal("old_value")
		mockCache.Set(ctx, key, oldValueData, time.Minute)

		err := cm.WriteThrough(ctx, func() error {
			// 模拟数据库写入
			return nil
		}, key)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// 验证缓存被失效
		data, err := mockCache.Get(ctx, key)
		if err == nil && data != nil {
			t.Errorf("Expected key to be invalidated, but it still exists")
		}
	})

	t.Run("写穿透失败", func(t *testing.T) {
		key := "write_key_fail"
		oldValueData, _ := json.Marshal("old_value")
		mockCache.Set(ctx, key, oldValueData, time.Minute)

		err := cm.WriteThrough(ctx, func() error {
			return errors.New("database write failed")
		}, key)

		if err == nil {
			t.Errorf("Expected error, got nil")
		}

		// 验证缓存未被失效（因为写入失败）
		data, err := mockCache.Get(ctx, key)
		if err != nil || data == nil {
			t.Errorf("Expected key to still exist after failed write, but it was deleted")
		}
	})

	t.Run("多个键失效", func(t *testing.T) {
		key1 := "write_key_1"
		key2 := "write_key_2"
		value1Data, _ := json.Marshal("value1")
		value2Data, _ := json.Marshal("value2")
		mockCache.Set(ctx, key1, value1Data, time.Minute)
		mockCache.Set(ctx, key2, value2Data, time.Minute)

		err := cm.WriteThrough(ctx, func() error {
			return nil
		}, key1, key2)

		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		data1, err1 := mockCache.Get(ctx, key1)
		if err1 == nil && data1 != nil {
			t.Errorf("Expected key1 to be invalidated")
		}
		data2, err2 := mockCache.Get(ctx, key2)
		if err2 == nil && data2 != nil {
			t.Errorf("Expected key2 to be invalidated")
		}
	})
}
