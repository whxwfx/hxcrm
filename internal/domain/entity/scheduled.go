package entity

import "time"

// ScheduledTask 前端配置的定时任务（执行时机 + 已注册方法）。
// Entity 不含 JSON 标签；序列化由 Spec 负责。
type ScheduledTask struct {
	Name           string    `gorm:"primaryKey;size:128"`
	Description    string    `gorm:"size:512"`
	Schedule       string    `gorm:"size:128;not null"`
	WithSeconds    bool      `gorm:"not null;default:false"`
	ExecutorType   string    `gorm:"size:32;not null;default:method"`
	ExecutorConfig string    `gorm:"type:text"`
	Group          string    `gorm:"column:task_group;size:64"`
	Retry          int       `gorm:"not null;default:0"`
	TimeoutSec     int       `gorm:"not null;default:0"`
	Policy         int       `gorm:"not null;default:0"`
	Enabled        bool      `gorm:"not null"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime"`
}

func (ScheduledTask) TableName() string { return "scheduled_tasks" }
