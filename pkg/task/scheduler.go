package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"

	"go.uber.org/zap"

	"time"

	"github.com/robfig/cron/v3"

	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

var (
	ErrTaskExists   = errors.New("task already exists")
	ErrTaskNotFound = errors.New("task not found")
	ErrSchedule     = errors.New("invalid schedule")
)

// ExecutionPolicy 执行策略。
type ExecutionPolicy int

const (
	AllowConcurrent ExecutionPolicy = iota
	ForbidConcurrent
	SkipIfRunning
)

// TaskOptions 调度配置。
type TaskOptions struct {
	Managed        bool      // Only persisted tasks participate in cluster reconciliation.
	Revision       time.Time // Last persisted task update, used for conditional admission.
	Schedule       string
	Description    string
	Group          string // timer cronName；空则 GroupDefault
	Retry          int
	Timeout        time.Duration
	Policy         ExecutionPolicy
	WithSeconds    bool
	ExecutorType   string
	ExecutorConfig json.RawMessage
}

// DefaultTaskOptions 默认配置。
func DefaultTaskOptions(schedule string) TaskOptions {
	return TaskOptions{
		Schedule: schedule,
		Timeout:  time.Minute,
		Policy:   AllowConcurrent,
		Group:    GroupDefault,
	}
}

// TaskStats 内部统计。
type TaskStats struct {
	LastStart time.Time
	LastEnd   time.Time
	NextRun   time.Time
	Success   int64
	Failure   int64
	LastError error
	LastCost  time.Duration
}

// TaskStatsView 对外统计视图。
type TaskStatsView struct {
	Name      string
	LastStart time.Time
	LastEnd   time.Time
	NextRun   time.Time
	Success   int64
	Failure   int64
	LastError string
	LastCost  time.Duration
}

type taskEntry struct {
	task    Task
	spec    TaskOptions
	group   string
	entryID cron.EntryID
	enabled bool
	guard   *sync.RWMutex
	slots   chan struct{}
}

// Scheduler 任务调度器（内置多 Cron 分组 Timer）。
type Scheduler struct {
	admit     Admission
	observer  func(context.Context, CompletedRun)
	log       *zap.Logger
	timer     Timer
	entries   map[string]*taskEntry
	stats     map[string]*TaskStats
	logs      *LogStore
	methods   *MethodRegistry
	mu        sync.RWMutex
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	isRunning bool
	muRunning sync.RWMutex
}

// NewScheduler 创建调度器。
func NewScheduler(parent context.Context) *Scheduler { return NewSchedulerWithLogger(parent, zap.L()) }
func NewSchedulerWithLogger(parent context.Context, log *zap.Logger) *Scheduler {
	if log == nil {
		log = zap.L()
	}
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	return &Scheduler{log: log,
		timer:   NewTimer(cron.WithParser(scheduleParser)),
		entries: make(map[string]*taskEntry),
		stats:   make(map[string]*TaskStats),
		logs:    NewLogStore(2000),
		methods: NewMethodRegistry(),
		ctx:     ctx,
		cancel:  cancel,
	}
}

// SetObserver installs a synchronous completion hook. The task concurrency policy still applies.
func (s *Scheduler) SetObserver(fn func(context.Context, CompletedRun)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.observer = fn
}

// Methods 返回方法注册表。
func (s *Scheduler) Methods() *MethodRegistry { return s.methods }

// Logs 返回执行日志存储。
func (s *Scheduler) Logs() *LogStore { return s.logs }

func (s *Scheduler) cronEntry(group string, id cron.EntryID) cron.Entry {
	if id == 0 {
		return cron.Entry{}
	}
	m, ok := s.timer.FindCron(group)
	if !ok || m == nil || m.Cron() == nil {
		return cron.Entry{}
	}
	return m.Cron().Entry(id)
}

func (s *Scheduler) scheduleFunc(group, schedule, taskName string, entry *taskEntry) (cron.EntryID, error) {
	id, err := s.timer.AddTaskByFunc(group, schedule, func() {
		s.executeTask(s.ctx, entry, "cron")
	}, taskName)
	if err != nil {
		return 0, err
	}
	if s.IsRunning() {
		s.timer.StartCron(group)
	}
	return id, nil
}

// Start 启动全部 cron 分组。
func (s *Scheduler) Start() error {
	s.muRunning.Lock()
	defer s.muRunning.Unlock()
	if s.isRunning {
		return nil
	}
	s.timer.StartAll()
	s.isRunning = true
	s.log.Info("scheduler started")
	return nil
}

// Stop 停止（兼容旧调用）。
func (s *Scheduler) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = s.Shutdown(ctx)
}

// Shutdown 优雅停机。
func (s *Scheduler) Shutdown(ctx context.Context) error {
	s.muRunning.Lock()
	if !s.isRunning {
		s.muRunning.Unlock()
		return nil
	}
	s.timer.StopAll()
	s.isRunning = false
	s.cancel()
	s.muRunning.Unlock()
	s.log.Info("scheduler stopping")

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		s.log.Warn("scheduler shutdown timeout")
		return ctx.Err()
	case <-done:
		s.log.Info("scheduler stopped")
		return nil
	}
}

// IsRunning 是否已启动。
func (s *Scheduler) IsRunning() bool {
	s.muRunning.RLock()
	defer s.muRunning.RUnlock()
	return s.isRunning
}

// Stats 全部任务统计。
func (s *Scheduler) Stats() []TaskStatsView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]TaskStatsView, 0, len(s.stats))
	for name, stats := range s.stats {
		view := TaskStatsView{
			Name:      name,
			LastStart: stats.LastStart,
			LastEnd:   stats.LastEnd,
			NextRun:   stats.NextRun,
			Success:   stats.Success,
			Failure:   stats.Failure,
			LastCost:  stats.LastCost,
		}
		if stats.LastError != nil {
			view.LastError = stats.LastError.Error()
		}
		out = append(out, view)
	}
	return out
}

// List 列出任务。
func (s *Scheduler) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Task, 0, len(s.entries))
	for _, entry := range s.entries {
		out = append(out, entry.task)
	}
	return out
}

// Get 获取任务。
func (s *Scheduler) Get(name string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[name]
	if !ok {
		return nil, false
	}
	return entry.task, true
}

// GetSpec 获取调度配置。
func (s *Scheduler) GetSpec(name string) (TaskOptions, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[name]
	if !ok {
		return TaskOptions{}, false
	}
	return entry.spec, true
}

// Add 注册任务。
func (s *Scheduler) Add(job Task, spec TaskOptions) error {
	if job == nil {
		return fmt.Errorf("task is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	name := job.Name()
	if name == "" {
		return fmt.Errorf("task name is required")
	}
	if _, exists := s.entries[name]; exists {
		return fmt.Errorf("%w: %s", ErrTaskExists, name)
	}
	if _, err := parseSchedule(spec.Schedule); err != nil {
		return fmt.Errorf("%w %s: %w", ErrSchedule, spec.Schedule, err)
	}

	group := resolveGroup(spec.Group)
	spec.Group = group
	entry := &taskEntry{
		task:    job,
		spec:    spec,
		group:   group,
		enabled: true,
		guard:   new(sync.RWMutex),
		slots:   make(chan struct{}, 16),
	}
	id, err := s.scheduleFunc(group, spec.Schedule, name, entry)
	if err != nil {
		return fmt.Errorf("failed to add task %s: %w", name, err)
	}
	entry.entryID = id
	s.entries[name] = entry
	s.stats[name] = &TaskStats{}
	if cronEntry := s.cronEntry(group, id); cronEntry.Valid() {
		s.stats[name].NextRun = cronEntry.Next
	}
	return nil
}

// Remove 删除任务。
func (s *Scheduler) Remove(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	if entry.entryID != 0 {
		s.timer.RemoveCronTask(entry.group, entry.entryID)
	}
	delete(s.entries, name)
	delete(s.stats, name)
	s.log.Debug("task removed", zap.String("task", name))
	return nil
}

// Update 更新任务配置（保留执行体，替换调度）。
func (s *Scheduler) Update(job Task, spec TaskOptions) error {
	if job == nil {
		return fmt.Errorf("task is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	name := job.Name()
	old, ok := s.entries[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	if _, err := parseSchedule(spec.Schedule); err != nil {
		return fmt.Errorf("%w %s: %w", ErrSchedule, spec.Schedule, err)
	}

	if old.entryID != 0 {
		s.timer.RemoveCronTask(old.group, old.entryID)
	}

	group := resolveGroup(spec.Group)
	if group == GroupDefault && old.group != "" {
		group = old.group
	}
	spec.Group = group

	entry := &taskEntry{
		task:    job,
		spec:    spec,
		group:   group,
		enabled: old.enabled,
		guard:   old.guard,
		slots:   old.slots,
	}
	if !entry.enabled {
		s.entries[name] = entry
		if stats, exists := s.stats[name]; exists {
			stats.NextRun = time.Time{}
		}
		s.log.Debug("task updated", zap.String("task", name))
		return nil
	}

	id, err := s.scheduleFunc(group, spec.Schedule, name, entry)
	if err != nil {
		return fmt.Errorf("failed to update task %s: %w", name, err)
	}
	entry.entryID = id
	s.entries[name] = entry
	if cronEntry := s.cronEntry(group, id); cronEntry.Valid() {
		if stats, exists := s.stats[name]; exists {
			stats.NextRun = cronEntry.Next
		}
	}
	s.log.Debug("task updated", zap.String("task", name))
	return nil
}

// IsEnabled 是否在调度中。
func (s *Scheduler) IsEnabled(name string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[name]
	if !ok {
		return false, fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	return entry.enabled, nil
}

// SetEnabled 暂停/恢复调度。
func (s *Scheduler) SetEnabled(name string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	if entry.enabled == enabled {
		return nil
	}
	if !enabled {
		if entry.entryID != 0 {
			s.timer.RemoveCronTask(entry.group, entry.entryID)
			entry.entryID = 0
		}
		entry.enabled = false
		if stats, exists := s.stats[name]; exists {
			stats.NextRun = time.Time{}
		}
		return nil
	}

	group := resolveGroup(entry.spec.Group)
	if group == GroupDefault && entry.group != "" {
		group = entry.group
	}
	id, err := s.scheduleFunc(group, entry.spec.Schedule, name, entry)
	if err != nil {
		return fmt.Errorf("failed to resume task %s: %w", name, err)
	}
	entry.entryID = id
	entry.enabled = true
	if cronEntry := s.cronEntry(group, id); cronEntry.Valid() {
		if stats, exists := s.stats[name]; exists {
			stats.NextRun = cronEntry.Next
		}
	}
	return nil
}

// NextRun 下次执行时间。
func (s *Scheduler) NextRun(name string) (time.Time, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[name]
	if !ok {
		return time.Time{}, fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	cronEntry := s.cronEntry(entry.group, entry.entryID)
	if !cronEntry.Valid() {
		return time.Time{}, fmt.Errorf("task %s entry is invalid", name)
	}
	return cronEntry.Next, nil
}

// LastRun 上次开始时间。
func (s *Scheduler) LastRun(name string) (time.Time, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stats, ok := s.stats[name]
	if !ok {
		return time.Time{}, fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	return stats.LastStart, nil
}

// GetTaskStats 按名称返回统计副本。
func (s *Scheduler) GetTaskStats() map[string]TaskStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]TaskStats, len(s.stats))
	for name, stats := range s.stats {
		out[name] = *stats
	}
	return out
}

// ClearGroup 停止并清空某个 cron 分组，同时移除该组下的任务索引。
func (s *Scheduler) ClearGroup(group string) {
	group = resolveGroup(group)
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, entry := range s.entries {
		if entry.group == group {
			delete(s.entries, name)
			delete(s.stats, name)
		}
	}
	s.timer.Clear(group)
}

// RunNow 立即执行一次任务（走与定时触发相同的重试/日志路径），返回日志 ID。
func (s *Scheduler) RunNow(name string) (string, error) {
	return s.RunNowContext(s.ctx, name)
}

// RunNowContext carries the caller's request ID while retaining scheduler-owned
// cancellation and per-attempt deadlines.
func (s *Scheduler) RunNowContext(ctx context.Context, name string) (string, error) {
	s.mu.RLock()
	entry, ok := s.entries[name]
	s.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	id := s.executeTask(logger.WithRequestID(s.ctx, logger.RequestID(ctx)), entry, "manual")
	if id == "" {
		return "", fmt.Errorf("task %s skipped or unavailable", name)
	}
	return id, nil
}

// routineLog 把周期触发的正常过程记为 debug。手动触发仍记 info，失败日志不走这里。
func (s *Scheduler) routineLog(log *zap.Logger, trigger string) func(string, ...zap.Field) {
	if trigger == "manual" {
		return log.Info
	}
	return log.Debug
}

func (s *Scheduler) executeTask(ctx context.Context, entry *taskEntry, trigger string) string {
	s.muRunning.RLock()
	if s.ctx.Err() != nil {
		s.muRunning.RUnlock()
		return ""
	}
	s.wg.Add(1)
	s.muRunning.RUnlock()
	defer s.wg.Done()

	name := entry.task.Name()
	s.mu.RLock()
	current := s.entries[name] == entry && entry.enabled
	spec := entry.spec
	observer := s.observer
	admit := s.admit
	s.mu.RUnlock()
	if !current {
		return ""
	}
	if !s.acquireTaskSlot(entry, name) {
		return ""
	}
	defer func() { <-entry.slots }()

	slot, ok := s.cronSlot(entry, trigger, admit != nil)
	if !ok {
		return ""
	}
	if !s.lockTaskPolicy(ctx, entry, spec, name, trigger) {
		return ""
	}
	defer s.unlockTaskPolicy(entry, spec)

	s.mu.RLock()
	current = s.entries[name] == entry && entry.enabled
	s.mu.RUnlock()
	if !current || ctx.Err() != nil {
		return ""
	}
	if admit != nil {
		release, admitted, err := admit(ctx, name, spec, slot)
		if err != nil {
			s.log.Error("task admission failed", zap.String("task", name), zap.Error(err))
			return ""
		}
		if !admitted {
			return ""
		}
		if release != nil {
			defer release()
		}
	}
	return s.runAdmittedTask(ctx, entry, spec, observer, name, trigger)
}

func (s *Scheduler) acquireTaskSlot(entry *taskEntry, name string) bool {
	select {
	case entry.slots <- struct{}{}:
		return true
	default:
		s.log.Warn("task capacity exhausted", zap.String("task", name))
		return false
	}
}

func (s *Scheduler) cronSlot(entry *taskEntry, trigger string, needed bool) (time.Time, bool) {
	if trigger != "cron" || !needed {
		return time.Time{}, true
	}
	s.mu.RLock()
	slot := s.cronEntry(entry.group, entry.entryID).Prev
	s.mu.RUnlock()
	return slot, !slot.IsZero()
}

func (s *Scheduler) lockTaskPolicy(ctx context.Context, entry *taskEntry, spec TaskOptions, name, trigger string) bool {
	switch spec.Policy {
	case SkipIfRunning:
		if !entry.guard.TryLock() {
			s.routineLog(logger.FromContext(ctx, s.log), trigger)("task already running", zap.String("task", name), zap.String("trigger", trigger))
			return false
		}
	case ForbidConcurrent:
		entry.guard.Lock()
	default:
		entry.guard.RLock()
	}
	return true
}

func (s *Scheduler) unlockTaskPolicy(entry *taskEntry, spec TaskOptions) {
	switch spec.Policy {
	case SkipIfRunning, ForbidConcurrent:
		entry.guard.Unlock()
	default:
		entry.guard.RUnlock()
	}
}

func (s *Scheduler) runAdmittedTask(ctx context.Context, entry *taskEntry, spec TaskOptions, observer func(context.Context, CompletedRun), name, trigger string) string {
	logID := s.logs.Begin(name, name)
	startTime := time.Now()
	if logger.RequestID(ctx) == "" {
		ctx = logger.WithRequestID(ctx, logID)
	}
	ctx = logger.WithExecutionID(ctx, logID)
	taskLog := logger.FromContext(ctx, s.log).With(zap.String("task", name), zap.String("trigger", trigger), zap.String("executor", spec.ExecutorType))
	write := s.routineLog(taskLog, trigger)
	write("task started")

	s.mu.Lock()
	stats, exists := s.stats[name]
	if !exists {
		stats = &TaskStats{}
		s.stats[name] = stats
	}
	stats.LastStart = startTime
	s.mu.Unlock()

	err, attempts := s.runTaskAttempts(ctx, entry.task, spec, observer != nil, taskLog)
	endTime := time.Now()
	duration := endTime.Sub(startTime)
	s.logs.Finish(logID, err)
	s.recordTaskResult(entry, stats, name, endTime, duration, err)
	cost := zap.Int64("duration_ms", duration.Milliseconds())
	if err != nil {
		taskLog.Error("task failed", cost, zap.String("error_type", fmt.Sprintf("%T", err)))
	} else {
		write("task completed", cost)
	}
	if observer != nil {
		observer(ctx, CompletedRun{ID: logID, Name: name, Trigger: trigger, Executor: spec.ExecutorType, StartedAt: startTime, FinishedAt: endTime, Attempts: attempts, Err: err})
	}
	return logID
}

func (s *Scheduler) runTaskAttempts(ctx context.Context, job Task, spec TaskOptions, keepAttempts bool, taskLog *zap.Logger) (error, []Attempt) {
	timeout := spec.Timeout
	if timeout <= 0 {
		timeout = time.Minute
	}
	retries := spec.Retry
	if retries < 0 {
		retries = 0
	}
	backoff := time.Second
	var attempts []Attempt
	var err error
	for attempt := 0; attempt <= retries; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, timeout)
		started := time.Now()
		err = executeAttempt(attemptCtx, job, taskLog)
		if keepAttempts {
			attempts = append(attempts, Attempt{Duration: time.Since(started), Err: err})
		}
		cancel()
		if err == nil {
			break
		}
		taskLog.Warn("task attempt failed", zap.Int("attempt", attempt+1), zap.String("error_type", fmt.Sprintf("%T", err)))
		if attempt < retries {
			d := backoff * time.Duration(1<<uint(min(attempt, 5)))
			if d > 30*time.Second {
				d = 30 * time.Second
			}
			select {
			case <-s.ctx.Done():
				err = s.ctx.Err()
				attempt = retries
			case <-time.After(d):
			}
		}
	}
	return err, attempts
}

func (s *Scheduler) recordTaskResult(entry *taskEntry, stats *TaskStats, name string, endTime time.Time, duration time.Duration, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stats.LastEnd = endTime
	stats.LastCost = duration
	if err != nil {
		stats.Failure++
		stats.LastError = err
	} else {
		stats.Success++
		stats.LastError = nil
	}
	if s.entries[name] == entry && entry.enabled {
		if cronEntry := s.cronEntry(entry.group, entry.entryID); cronEntry.Valid() {
			stats.NextRun = cronEntry.Next
		}
	}
}

// panicText 保留原始 panic 值，超长时截断，避免单条日志被异常值撑爆。
func panicText(value any) string {
	text := fmt.Sprintf("%v", value)
	const max = 512
	if len(text) > max {
		return text[:max]
	}
	return text
}

// executeAttempt 隔离任务异常，避免单个任务中断整个调度进程。
func executeAttempt(ctx context.Context, job Task, log *zap.Logger) (err error) {
	defer func() {
		if value := recover(); value != nil {
			// panic 值可能含凭据，只进进程日志，不进任务历史和统计。
			log.Error("task panicked",
				zap.String("panic_type", fmt.Sprintf("%T", value)),
				zap.String("panic_value", panicText(value)),
				zap.ByteString("stack", debug.Stack()))
			err = ErrTaskPanic
		}
	}()
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = job.Execute(ctx); err != nil {
		return err
	}
	return ctx.Err()
}

// Admission gates a whole execution including retries. The slot is zero for
// manual invocation and the scheduled cron time for automatic invocation.
type Admission func(context.Context, string, TaskOptions, time.Time) (release func(), admitted bool, err error)

func (s *Scheduler) SetAdmission(fn Admission) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.admit = fn
}
