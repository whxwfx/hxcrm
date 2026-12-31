package spec

import "time"

// EventHealthView 事件中心健康状态（内部契约，供 usecase → controller 映射）。
type EventHealthView struct {
	Healthy   bool      `json:"healthy"`
	Running   bool      `json:"running"`
	LastError string    `json:"lastError,omitempty"`
	CheckedAt time.Time `json:"checkedAt"`
}

// EventStatsView 事件中心统计。
// Pending 仅统计订阅队列，未知时为 nil。
type EventStatsView struct {
	Published   int64             `json:"published"`
	Consumed    int64             `json:"consumed"`
	Failed      int64             `json:"failed"`
	Pending     *int64            `json:"pending"`
	Subscribers int64             `json:"subscribers"`
	Recent      []EventRecordView `json:"recent"`
}

// EventRecordView 只保留处理元数据。
type EventRecordView struct {
	At          time.Time `json:"at"`
	Event       string    `json:"event"`
	Outcome     string    `json:"outcome"`
	RequestID   string    `json:"requestID"`
	ExecutionID string    `json:"executionID,omitempty"`
	DurationMs  int64     `json:"durationMs"`
}
