package cache

import (
	"fmt"
)

// ErrorType 表示缓存错误的类型
type ErrorType string

const (
	// ErrorTypeNotFound 表示缓存键不存在
	ErrorTypeNotFound ErrorType = "not_found"
	// ErrorTypeNotEnabled 表示缓存未启用
	ErrorTypeNotEnabled ErrorType = "not_enabled"
	// ErrorTypeNotSupported 表示操作不支持
	ErrorTypeNotSupported ErrorType = "not_supported"
	// ErrorTypeNotInitialized 表示缓存未初始化
	ErrorTypeNotInitialized ErrorType = "not_initialized"
	// ErrorTypeConnection 表示连接错误
	ErrorTypeConnection ErrorType = "connection"
	// ErrorTypeOperation 表示操作错误
	ErrorTypeOperation ErrorType = "operation"
	// ErrorTypeTimeout 表示超时错误
	ErrorTypeTimeout ErrorType = "timeout"
)

// CacheError 表示缓存相关的错误
type CacheError struct {
	Type    ErrorType
	Message string
	Key     string // 可选的缓存键
	Op      string // 可选的操作名称
	Err     error  // 底层错误
}

// Unwrap 让 errors.Is 透过包装看到底层错误。
// RedisCache.Get 靠它把 redis.Nil 识别为键不存在，从而返回 nil, nil。
func (e *CacheError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Is 让 errors.Is(err, ErrCacheNotFound) 这类对哨兵错误的判断按「类型」匹配。
// 只有 target 是不带 Key / Op / Err 的哨兵时才按类型匹配，避免误伤带上下文的错误。
func (e *CacheError) Is(target error) bool {
	t, ok := target.(*CacheError)
	if !ok || e == nil || t == nil {
		return false
	}
	if t == e {
		return true
	}
	return t.Err == nil && t.Key == "" && t.Op == "" && t.Type == e.Type
}

// Error 实现 error 接口
func (e *CacheError) Error() string {
	var msg string
	switch {
	case e.Message != "" && e.Key != "":
		msg = fmt.Sprintf("cache error [%s]: %s (key: %s, op: %s)", e.Type, e.Message, e.Key, e.Op)
	case e.Message != "" && e.Op != "":
		msg = fmt.Sprintf("cache error [%s]: %s (op: %s)", e.Type, e.Message, e.Op)
	case e.Message != "":
		msg = fmt.Sprintf("cache error [%s]: %s", e.Type, e.Message)
	case e.Err != nil:
		return fmt.Sprintf("cache error [%s]: %v", e.Type, e.Err)
	default:
		return fmt.Sprintf("cache error [%s]", e.Type)
	}
	if e.Err != nil {
		return msg + ": " + e.Err.Error()
	}
	return msg
}

// 预定义的错误变量，使用 errors.New 创建以便支持 errors.Is
var (
	ErrCacheNotFound   = &CacheError{Type: ErrorTypeNotFound, Message: "cache not found"}
	ErrCacheNotEnabled = &CacheError{Type: ErrorTypeNotEnabled, Message: "cache not enabled"}
	ErrCacheNotSupport = &CacheError{Type: ErrorTypeNotSupported, Message: "cache not supported"}
	ErrCacheNotInit    = &CacheError{Type: ErrorTypeNotInitialized, Message: "cache not initialized"}
)

// NewCacheError 创建一个新的缓存错误
func NewCacheError(errType ErrorType, message string, opts ...ErrorOption) *CacheError {
	err := &CacheError{
		Type:    errType,
		Message: message,
	}
	for _, opt := range opts {
		opt(err)
	}
	return err
}

// ErrorOption 用于配置 CacheError 的选项
type ErrorOption func(*CacheError)

// WithKey 设置缓存键
func WithKey(key string) ErrorOption {
	return func(e *CacheError) {
		e.Key = key
	}
}

// WithOp 设置操作名称
func WithOp(op string) ErrorOption {
	return func(e *CacheError) {
		e.Op = op
	}
}

// WithError 设置底层错误
func WithError(err error) ErrorOption {
	return func(e *CacheError) {
		e.Err = err
	}
}

// WrapError 包装一个错误为 CacheError
func WrapError(err error, errType ErrorType, message string, opts ...ErrorOption) *CacheError {
	cacheErr := NewCacheError(errType, message, opts...)
	cacheErr.Err = err
	return cacheErr
}
