package task

import "context"

// Task 可调度任务：名称 + 执行逻辑。
type Task interface {
	Name() string
	Execute(ctx context.Context) error
}

// FuncTask 用函数实现 Task。
type FuncTask struct {
	name string
	fn   func(ctx context.Context) error
}

// NewFuncTask 创建函数任务。
func NewFuncTask(name string, fn func(ctx context.Context) error) *FuncTask {
	return &FuncTask{name: name, fn: fn}
}

func (t *FuncTask) Name() string { return t.name }

func (t *FuncTask) Execute(ctx context.Context) error {
	if t == nil || t.fn == nil {
		return nil
	}
	return t.fn(ctx)
}
