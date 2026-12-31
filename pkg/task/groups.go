package task

// 预置 cron 分组名。同一分组共享一个 robfig/cron 实例，由包内 Timer 管理。
const (
	// GroupDefault 未指定分组时的默认组。
	GroupDefault = "default"
	// GroupSystem 系统内置清理类任务。
	GroupSystem = "system"
	// GroupAdmin 管理端动态创建的任务。
	GroupAdmin = "admin"
)

func resolveGroup(group string) string {
	if group == "" {
		return GroupDefault
	}
	return group
}
