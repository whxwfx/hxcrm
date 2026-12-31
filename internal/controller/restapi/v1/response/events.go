package response

import "time"

// EventHealth 事件中心健康响应 DTO。
type EventHealth struct {
	Healthy   bool      `json:"healthy"`
	Running   bool      `json:"running"`
	LastError string    `json:"lastError,omitempty"`
	CheckedAt time.Time `json:"checkedAt"`
}

// EventStats 事件中心统计响应 DTO。
type EventStats struct {
	Published   int64         `json:"published"`
	Consumed    int64         `json:"consumed"`
	Failed      int64         `json:"failed"`
	Pending     *int64        `json:"pending"`
	Subscribers int64         `json:"subscribers"`
	Recent      []EventRecord `json:"recent"`
}

// EventRecord 只保留处理元数据。
type EventRecord struct {
	At          time.Time `json:"at"`
	Event       string    `json:"event"`
	Outcome     string    `json:"outcome"`
	RequestID   string    `json:"requestID"`
	ExecutionID string    `json:"executionID,omitempty"`
	DurationMs  int64     `json:"durationMs"`
}
