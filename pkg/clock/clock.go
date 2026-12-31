package clock

import (
	"sync"
	"time"
)

// Clock 时间接口
type Clock interface{ Now() time.Time }

// 系统时间
type System struct{}

// 系统时间
func (System) Now() time.Time { return time.Now().UTC() }

// 手动时间
type Manual struct {
	mu sync.Mutex
	t  time.Time
}

// 创建手动时间
func NewManual(t time.Time) *Manual { return &Manual{t: t.UTC()} }

// 获取手动时间
func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.t
}

// 前进时间
func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	m.t = m.t.Add(d)
	m.mu.Unlock()
}
