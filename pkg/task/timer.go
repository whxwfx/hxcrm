package task

import (
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
)

// CronTask 某个 cron 分组下的一条任务元数据。
type CronTask struct {
	EntryID  cron.EntryID
	Spec     string
	TaskName string
}

// CronGroup 管理一个命名 cron 实例及其任务索引。
type CronGroup struct {
	cron  *cron.Cron
	tasks map[cron.EntryID]*CronTask
}

// Cron 返回底层 cron 实例（只读用途：查 Entry / Next 等）。
func (m *CronGroup) Cron() *cron.Cron {
	if m == nil {
		return nil
	}
	return m.cron
}

// Tasks 返回任务快照副本。
func (m *CronGroup) Tasks() map[cron.EntryID]*CronTask {
	if m == nil {
		return nil
	}
	out := make(map[cron.EntryID]*CronTask, len(m.tasks))
	for id, t := range m.tasks {
		cp := *t
		out[id] = &cp
	}
	return out
}

// Timer 多 Cron 分组管理接口。
type Timer interface {
	AddTaskByFunc(cronName, spec string, task func(), taskName string, option ...cron.Option) (cron.EntryID, error)
	FindCron(cronName string) (*CronGroup, bool)
	StartCron(cronName string)
	StopCron(cronName string)
	StartAll()
	StopAll()
	RemoveCronTask(cronName string, id cron.EntryID)
	Clear(cronName string)
}

type cronTimer struct {
	cronList    map[string]*CronGroup
	defaultOpts []cron.Option
	mu          sync.Mutex
}

// NewTimer 创建 Timer。defaultOpts 会在首次创建某个 cronName 时应用到 cron.New。
func NewTimer(defaultOpts ...cron.Option) Timer {
	return &cronTimer{
		cronList:    make(map[string]*CronGroup),
		defaultOpts: append([]cron.Option(nil), defaultOpts...),
	}
}

func (t *cronTimer) ensureManager(cronName string, option ...cron.Option) *CronGroup {
	if m, ok := t.cronList[cronName]; ok {
		return m
	}
	opts := make([]cron.Option, 0, len(t.defaultOpts)+len(option))
	opts = append(opts, t.defaultOpts...)
	opts = append(opts, option...)
	m := &CronGroup{
		cron:  cron.New(opts...),
		tasks: make(map[cron.EntryID]*CronTask),
	}
	t.cronList[cronName] = m
	return m
}

func (t *cronTimer) AddTaskByFunc(cronName, spec string, fun func(), taskName string, option ...cron.Option) (cron.EntryID, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if cronName == "" {
		return 0, fmt.Errorf("cronName is required")
	}
	if fun == nil {
		return 0, fmt.Errorf("task func is nil")
	}
	m := t.ensureManager(cronName, option...)
	id, err := m.cron.AddFunc(spec, fun)
	if err != nil {
		return 0, err
	}
	m.tasks[id] = &CronTask{EntryID: id, Spec: spec, TaskName: taskName}
	return id, nil
}

func (t *cronTimer) FindCron(cronName string) (*CronGroup, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v, ok := t.cronList[cronName]
	return v, ok
}

func (t *cronTimer) StartCron(cronName string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if m, ok := t.cronList[cronName]; ok {
		m.cron.Start()
	}
}

func (t *cronTimer) StopCron(cronName string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if m, ok := t.cronList[cronName]; ok {
		m.cron.Stop()
	}
}

func (t *cronTimer) StartAll() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, m := range t.cronList {
		m.cron.Start()
	}
}

func (t *cronTimer) StopAll() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, m := range t.cronList {
		m.cron.Stop()
	}
}

func (t *cronTimer) RemoveCronTask(cronName string, id cron.EntryID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if m, ok := t.cronList[cronName]; ok {
		m.cron.Remove(id)
		delete(m.tasks, id)
	}
}

func (t *cronTimer) Clear(cronName string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if m, ok := t.cronList[cronName]; ok {
		m.cron.Stop()
		delete(t.cronList, cronName)
	}
}
