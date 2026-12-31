package request

import (
	"encoding/json"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// ScheduledTaskCreate 是创建定时任务的请求体。
type ScheduledTaskCreate struct {
	Name           string          `json:"name" binding:"required,max=128"`
	Schedule       string          `json:"schedule" binding:"required,max=128"`
	Description    string          `json:"description" binding:"omitempty,max=512"`
	WithSeconds    bool            `json:"withSeconds"`
	ExecutorType   string          `json:"executorType" binding:"omitempty,oneof=method http"`
	ExecutorConfig json.RawMessage `json:"executorConfig" swaggertype:"object"`
	Enabled        *bool           `json:"enabled"`
	Group          string          `json:"group" binding:"omitempty,max=64"`
	Retry          *int            `json:"retry" binding:"omitempty,min=0,max=10"`
	Policy         string          `json:"policy" binding:"omitempty,max=32"`
	TimeoutSec     *int            `json:"timeoutSec" binding:"omitempty,min=1,max=86400"`
}

func (r ScheduledTaskCreate) ToSpec() *spec.ScheduledTaskCreateInput {
	return &spec.ScheduledTaskCreateInput{
		Name: r.Name, Schedule: r.Schedule, Description: r.Description, WithSeconds: r.WithSeconds,
		ExecutorType: r.ExecutorType, ExecutorConfig: r.ExecutorConfig, Enabled: r.Enabled,
		Group: r.Group, Retry: r.Retry, Policy: r.Policy, TimeoutSec: r.TimeoutSec,
	}
}

// ScheduledTaskUpdate 是更新定时任务的请求体。指针字段省略表示保留原值。
type ScheduledTaskUpdate struct {
	Schedule       *string         `json:"schedule" binding:"omitempty,max=128"`
	Description    *string         `json:"description" binding:"omitempty,max=512"`
	WithSeconds    *bool           `json:"withSeconds"`
	ExecutorType   *string         `json:"executorType" binding:"omitempty,oneof=method http"`
	ExecutorConfig json.RawMessage `json:"executorConfig" swaggertype:"object"`
	Enabled        *bool           `json:"enabled"`
	Group          *string         `json:"group" binding:"omitempty,max=64"`
	Retry          *int            `json:"retry" binding:"omitempty,min=0,max=10"`
	Policy         *string         `json:"policy" binding:"omitempty,max=32"`
	TimeoutSec     *int            `json:"timeoutSec" binding:"omitempty,min=1,max=86400"`
}

func (r ScheduledTaskUpdate) ToSpec() *spec.ScheduledTaskUpdateInput {
	return &spec.ScheduledTaskUpdateInput{
		Schedule: r.Schedule, Description: r.Description, WithSeconds: r.WithSeconds,
		ExecutorType: r.ExecutorType, ExecutorConfig: r.ExecutorConfig, Enabled: r.Enabled,
		Group: r.Group, Retry: r.Retry, Policy: r.Policy, TimeoutSec: r.TimeoutSec,
	}
}

// ScheduledTaskQuery 接受旧版 current，优先使用统一的 page。
type ScheduledTaskQuery struct {
	TaskName     string `form:"taskName" binding:"omitempty,max=128"`
	ExecutorType string `form:"executorType" binding:"omitempty,max=32"`
	Enabled      *bool  `form:"enabled"`
	Page         int    `form:"page" binding:"omitempty,min=1,max=10000"`
	Current      int    `form:"current" binding:"omitempty,min=1,max=10000"`
	PageSize     int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
}

func (q ScheduledTaskQuery) ToSpec() (*spec.ScheduledTaskQuery, error) {
	page := q.Page
	if page == 0 {
		page = q.Current
	}
	p, err := ApplyPage(page, q.PageSize)
	if err != nil {
		return nil, err
	}
	return &spec.ScheduledTaskQuery{TaskName: q.TaskName, ExecutorType: q.ExecutorType, Enabled: q.Enabled, Page: p.Page, PageSize: p.PageSize}, nil
}
