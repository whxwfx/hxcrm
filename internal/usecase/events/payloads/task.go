package payloads

import "time"

// CleanupTaskPayload 定时清理任务事件负载。
type CleanupTaskPayload struct {
	Name        string     `json:"name"`
	TriggeredAt time.Time  `json:"triggered_at"`
	CutoffAt    *time.Time `json:"cutoff_at,omitempty"`
	BatchSize   int        `json:"batch_size,omitempty"`
}
