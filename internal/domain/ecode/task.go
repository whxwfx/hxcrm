package ecode

func init() {
	define(ErrCodeFailedToListTasks, Internal, "task_list_failed", "列出定时任务失败", "Failed to list scheduled tasks")
	define(ErrCodeFailedToCreateTask, Internal, "task_create_failed", "创建定时任务失败", "Failed to create scheduled task")
	define(ErrCodeFailedToUpdateTask, Internal, "task_update_failed", "更新定时任务失败", "Failed to update scheduled task")
	define(ErrCodeFailedToDeleteTask, Internal, "task_delete_failed", "删除定时任务失败", "Failed to delete scheduled task")
	define(ErrCodeFailedToTriggerTask, Internal, "task_trigger_failed", "触发定时任务失败", "Failed to trigger scheduled task")
	define(ErrCodeTaskNotFound, NotFound, "task_not_found", "定时任务不存在", "Scheduled task not found")
	define(ErrCodeTaskAlreadyExists, Conflict, "task_already_exists", "定时任务已存在", "Scheduled task already exists")
	define(ErrCodeTaskScheduleInvalid, InvalidArgument, "task_schedule_invalid", "定时任务调度表达式无效", "Invalid task schedule")
	define(ErrCodeTaskExecutorInvalid, InvalidArgument, "task_executor_invalid", "定时任务执行器配置无效", "Invalid task executor config")
}
