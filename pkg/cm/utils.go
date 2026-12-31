package cm

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// CacheUtils 缓存工具函数
type CacheUtils struct{}

// NewCacheUtils 创建缓存工具实例
func NewCacheUtils() *CacheUtils {
	return &CacheUtils{}
}

// GenerateKey 生成缓存键（支持复杂对象）
func (cu *CacheUtils) GenerateKey(prefix string, params ...any) string {
	if len(params) == 0 {
		return prefix
	}

	var keyParts []string
	keyParts = append(keyParts, prefix)

	for _, param := range params {
		keyParts = append(keyParts, cu.stringify(param))
	}

	return strings.Join(keyParts, ":")
}

// stringify 将任意类型转换为字符串
func (cu *CacheUtils) stringify(v any) string {
	if v == nil {
		return "nil"
	}

	switch val := v.(type) {
	case string:
		return val
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		return fmt.Sprintf("%t", val)
	case time.Time:
		return val.Format(time.RFC3339)
	case []byte:
		return hex.EncodeToString(val)
	default:
		// 对于复杂对象，使用JSON序列化后取MD5
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		hash := md5.Sum(data)
		return hex.EncodeToString(hash[:])[:16] // 取前16位
	}
}

// IsValidData 检查数据是否有效（
func (cu *CacheUtils) IsValidData(data any) bool {
	if data == nil {
		return false
	}

	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return false
		}
		val = val.Elem()
	}

	switch val.Kind() {
	case reflect.String:
		return val.String() != ""
	case reflect.Array, reflect.Slice:
		return val.Len() > 0
	case reflect.Map:
		return val.Len() > 0
	case reflect.Struct:
		return cu.hasNonZeroFields(val)
	default:
		return !val.IsZero()
	}
}

// hasNonZeroFields 检查结构体是否有非零字段
func (cu *CacheUtils) hasNonZeroFields(val reflect.Value) bool {
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		if !field.IsZero() {
			return true
		}
	}
	return false
}

// AssignData 安全地将数据赋值给目标
func (cu *CacheUtils) AssignData(src, dst any) error {
	if src == nil || dst == nil {
		return fmt.Errorf("source or destination is nil")
	}

	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	if dstVal.Kind() != reflect.Ptr {
		return fmt.Errorf("destination must be a pointer")
	}

	dstElem := dstVal.Elem()
	if !dstElem.CanSet() {
		return fmt.Errorf("destination is not settable")
	}

	// 处理指针类型
	if srcVal.Kind() == reflect.Ptr {
		if srcVal.IsNil() {
			return fmt.Errorf("source is nil pointer")
		}
		srcVal = srcVal.Elem()
	}

	// 类型匹配检查
	if srcVal.Type() == dstElem.Type() {
		dstElem.Set(srcVal)
		return nil
	}

	// 尝试类型转换
	if srcVal.CanConvert(dstElem.Type()) {
		dstElem.Set(srcVal.Convert(dstElem.Type()))
		return nil
	}

	return fmt.Errorf("cannot assign %T to %T", src, dst)
}

// CompressData 压缩数据（如果启用）
func (cu *CacheUtils) CompressData(data any, threshold int) (any, error) {
	if threshold <= 0 {
		return data, nil
	}

	// 将数据序列化为JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return data, fmt.Errorf("failed to marshal data: %w", err)
	}

	// 如果数据大小小于阈值，不压缩
	if len(jsonData) < threshold {
		return data, nil
	}

	// 这里可以添加实际的压缩逻辑
	// 目前返回原始数据，但标记为需要压缩
	return &CompressedData{
		Original: data,
		Size:     len(jsonData),
	}, nil
}

// DecompressData 解压数据
func (cu *CacheUtils) DecompressData(data any) (any, error) {
	if compressed, ok := data.(*CompressedData); ok {
		return compressed.Original, nil
	}
	return data, nil
}

// RetryWithBackoff 带退避的重试机制
func (cu *CacheUtils) RetryWithBackoff(ctx context.Context, maxRetries int, baseDelay time.Duration, fn func() error) error {
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if i < maxRetries {
			delay := time.Duration(i+1) * baseDelay
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	return fmt.Errorf("operation failed after %d retries: %w", maxRetries, lastErr)
}

// BatchOperation 批量操作工具
func (cu *CacheUtils) BatchOperation(ctx context.Context, items []any, batchSize int, fn func(batch []any) error) error {
	if len(items) == 0 {
		return nil
	}

	for i := 0; i < len(items); i += batchSize {
		end := min(i+batchSize, len(items))

		batch := items[i:end]
		if err := fn(batch); err != nil {
			return fmt.Errorf("batch operation failed at index %d: %w", i, err)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}

	return nil
}

// CompressedData 压缩数据包装器
type CompressedData struct {
	Original any
	Size     int
}
