package response

import (
	"encoding/json"
	"time"
)

// ScheduledTask 定时任务响应 DTO。
type ScheduledTask struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	Schedule       string          `json:"schedule"`
	WithSeconds    bool            `json:"withSeconds"`
	ExecutorType   string          `json:"executorType"`
	ExecutorConfig json.RawMessage `json:"executorConfig" swaggertype:"object"`
	Enabled        bool            `json:"enabled"`
	Group          string          `json:"group"`
	Policy         string          `json:"policy"`
	Retry          int             `json:"retry"`
	TimeoutSec     int             `json:"timeoutSec"`
	LastStart      time.Time       `json:"lastStart"`
	LastEnd        time.Time       `json:"lastEnd"`
	NextRun        time.Time       `json:"nextRun"`
	Success        int64           `json:"success"`
	Failure        int64           `json:"failure"`
	LastError      string          `json:"lastError,omitempty"`
	LastCostMs     int64           `json:"lastCostMs"`
	Status         string          `json:"status"`
	Percent        int             `json:"percent"`
}

// TaskMethod 可供前端选择的已注册方法。
type TaskMethod struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// TaskTrigger 手动触发结果。
type TaskTrigger struct {
	LogID string `json:"logId"`
}
