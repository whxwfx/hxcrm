package events

import (
	"sync"
	"sync/atomic"
	"time"
)

// EventStats 事件统计信息。计数器通过原子操作更新。
type EventStats struct {
	// Published 已发布事件数量。
	Published int64

	// Consumed 已成功处理的事件数量。
	Consumed int64

	// Failed 处理失败数量。
	Failed int64

	// Pending 为已订阅队列的消息数。无法获取完整数据时为 nil。
	Pending *int64

	// Subscribers 当前订阅者数量。
	Subscribers  int64
	Recent       []EventRecord
	HistoryError error
}

// NewEventStats 创建事件统计信息。
func NewEventStats() *EventStats {
	return &EventStats{}
}

// IncrementPublished 增加已发布事件计数。
func (s *EventStats) IncrementPublished() {
	atomic.AddInt64(&s.Published, 1)
}

// IncrementConsumed 增加已成功处理的事件计数。
func (s *EventStats) IncrementConsumed() {
	atomic.AddInt64(&s.Consumed, 1)
}

// IncrementFailed 增加处理失败计数。
func (s *EventStats) IncrementFailed() {
	atomic.AddInt64(&s.Failed, 1)
}

// EventHealth 事件总线健康状态。
type EventHealth struct {
	// Healthy 是否健康。
	Healthy bool

	// Running 是否正在运行。
	Running bool

	// LastError 最近一次错误。
	LastError string

	// CheckedAt 最近检查时间。
	CheckedAt time.Time

	mu sync.RWMutex
}

// NewEventHealth 创建尚未启动的健康状态。
func NewEventHealth() *EventHealth {
	return &EventHealth{}
}

// Mark 更新健康状态。
func (h *EventHealth) Mark(healthy, running bool, lastError string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.Healthy = healthy
	h.Running = running
	h.LastError = lastError
	h.CheckedAt = time.Now()
}

// Snapshot 返回健康状态副本，避免调用方和总线同时读写。
func (h *EventHealth) Snapshot() *EventHealth {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return &EventHealth{
		Healthy:   h.Healthy,
		Running:   h.Running,
		LastError: h.LastError,
		CheckedAt: h.CheckedAt,
	}
}

// Activity is transient. Observers must not persist message bodies or unfiltered metadata.
type Activity struct {
	EventRecord
	Payload  []byte
	ReplayOf string
	Reason   string
}

// EventRecord 只保留处理元数据。
type EventRecord struct {
	At          time.Time `json:"at"`
	Event       string    `json:"event"`
	Outcome     string    `json:"outcome"`
	RequestID   string    `json:"request_id"`
	ExecutionID string    `json:"execution_id"`
	DurationMs  int64     `json:"duration_ms"`
}
