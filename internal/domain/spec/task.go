package spec

import (
	"encoding/json"
	"time"
)

// ScheduledTaskQuery 定时任务列表查询。
type ScheduledTaskQuery struct {
	TaskName     string
	ExecutorType string
	Enabled      *bool
	Page         int
	PageSize     int
}

// ScheduledTaskCreateInput 是创建定时任务的入参。
// ExecutorConfig 指向已注册方法，例如 {"method_name":"cleanup_old_messages","params":{}}，或一份 HTTP 调用配置。
type ScheduledTaskCreateInput struct {
	Name           string          `json:"name"`
	Schedule       string          `json:"schedule"`
	Description    string          `json:"description"`
	WithSeconds    bool            `json:"withSeconds"`
	ExecutorType   string          `json:"executorType"`
	ExecutorConfig json.RawMessage `json:"executorConfig"`
	Enabled        *bool           `json:"enabled"`
	Group          string          `json:"group"`
	Retry          *int            `json:"retry"`
	Policy         string          `json:"policy"`
	TimeoutSec     *int            `json:"timeoutSec"`
}

// ScheduledTaskUpdateInput 是更新定时任务的入参。指针字段省略表示保留原值，显式 false 或空字符串才是新值。
// ExecutorConfig 为空表示整段保留。HTTP 配置里省略的认证头和请求体也保留原值。
type ScheduledTaskUpdateInput struct {
	Schedule       *string         `json:"schedule"`
	Description    *string         `json:"description"`
	WithSeconds    *bool           `json:"withSeconds"`
	ExecutorType   *string         `json:"executorType"`
	ExecutorConfig json.RawMessage `json:"executorConfig"`
	Enabled        *bool           `json:"enabled"`
	Group          *string         `json:"group"`
	Retry          *int            `json:"retry"`
	Policy         *string         `json:"policy"`
	TimeoutSec     *int            `json:"timeoutSec"`
}

// ScheduledTaskView 定时任务视图。
type ScheduledTaskView struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	Schedule       string          `json:"schedule"`
	WithSeconds    bool            `json:"withSeconds"`
	ExecutorType   string          `json:"executorType"`
	ExecutorConfig json.RawMessage `json:"executorConfig"`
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
	LastError      string          `json:"lastError"`
	LastCost       time.Duration   `json:"lastCost"`
	Status         string          `json:"status"`
	Percent        int             `json:"percent"`
}

// TaskMethodView 可供前端选择的已注册方法。
type TaskMethodView struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// TaskTriggerResult 手动触发结果。
type TaskTriggerResult struct {
	LogID string `json:"logId"`
}

// TaskLogQuery 任务日志查询。
type TaskLogQuery struct {
	TaskName string `form:"taskName"`
	Page     int    `form:"current"`
	PageSize int    `form:"pageSize"`
}

// TaskLogView 任务执行日志。
type TaskLogView struct {
	ID        string    `json:"id"`
	TaskName  string    `json:"taskName"`
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
	Success   bool      `json:"success"`
	Error     string    `json:"error"`
	Duration  int64     `json:"duration"`
}
