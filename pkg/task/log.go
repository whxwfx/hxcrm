package task

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrTaskPanic = errors.New("task panicked")

type CompletedRun struct {
	ID, Name, Trigger, Executor string
	StartedAt, FinishedAt       time.Time
	Attempts                    []Attempt
	Err                         error
}
type Attempt struct {
	Duration time.Duration
	Err      error
}

// ExecutionStatus 执行状态。
const (
	LogStatusRunning = "running"
	LogStatusSuccess = "success"
	LogStatusFailed  = "failed"
)

// ExecutionLog 单次执行日志。
type ExecutionLog struct {
	ID        string
	TaskID    string
	TaskName  string
	Status    string
	StartTime time.Time
	EndTime   time.Time
	Cost      time.Duration
	Error     string
}

// LogQuery 日志查询条件。
type LogQuery struct {
	TaskID    string
	Status    string
	StartTime time.Time
	EndTime   time.Time
	Page      int
	PageSize  int
}

// LogStore 内存环形执行日志。
type LogStore struct {
	mu      sync.RWMutex
	items   []ExecutionLog
	maxSize int
}

// NewLogStore 创建日志存储。
func NewLogStore(maxSize int) *LogStore {
	if maxSize <= 0 {
		maxSize = 1000
	}
	return &LogStore{items: make([]ExecutionLog, 0, maxSize), maxSize: maxSize}
}

// Begin 写入一条 running 日志，返回日志 ID。
func (s *LogStore) Begin(taskID, taskName string) string {
	id := uuid.NewString()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, ExecutionLog{
		ID:        id,
		TaskID:    taskID,
		TaskName:  taskName,
		Status:    LogStatusRunning,
		StartTime: time.Now(),
	})
	s.trimLocked()
	return id
}

// Finish 结束一条日志。
func (s *LogStore) Finish(id string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.items) - 1; i >= 0; i-- {
		if s.items[i].ID != id {
			continue
		}
		s.items[i].EndTime = time.Now()
		s.items[i].Cost = s.items[i].EndTime.Sub(s.items[i].StartTime)
		if err != nil {
			s.items[i].Status = LogStatusFailed
			s.items[i].Error = err.Error()
		} else {
			s.items[i].Status = LogStatusSuccess
			s.items[i].Error = ""
		}
		return
	}
}

// Query 按条件查询（新日志在前）。
func (s *LogStore) Query(q LogQuery) (items []ExecutionLog, total int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	filtered := make([]ExecutionLog, 0, len(s.items))
	for i := len(s.items) - 1; i >= 0; i-- {
		item := s.items[i]
		if q.TaskID != "" && item.TaskID != q.TaskID {
			continue
		}
		if q.Status != "" && item.Status != q.Status {
			continue
		}
		if !q.StartTime.IsZero() && item.StartTime.Before(q.StartTime) {
			continue
		}
		if !q.EndTime.IsZero() && item.StartTime.After(q.EndTime) {
			continue
		}
		filtered = append(filtered, item)
	}
	total = len(filtered)
	page := q.Page
	size := q.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	start := (page - 1) * size
	if start >= total {
		return []ExecutionLog{}, total
	}
	end := start + size
	if end > total {
		end = total
	}
	return filtered[start:end], total
}

func (s *LogStore) trimLocked() {
	if len(s.items) <= s.maxSize {
		return
	}
	overflow := len(s.items) - s.maxSize
	s.items = append([]ExecutionLog(nil), s.items[overflow:]...)
}
