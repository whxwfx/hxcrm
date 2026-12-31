package ecode

// 错误码集中在这里。10000 通用，11000 目录，12000 定时任务，13000 身份与协作。
const (
	ErrCodeInternalError   = 10000
	ErrCodeInvalidRequest  = 10001
	ErrCodeNotFound        = 10002
	ErrCodeUnauthorized    = 10003
	ErrCodeForbidden       = 10004
	ErrCodePayloadTooLarge = 10005
	ErrCodeRateLimited     = 10006
	ErrCodeAlreadyExists   = 10007
	ErrCodeConflict        = 10008
	ErrCodePrecondition    = 10009
	ErrCodeFailedToUpload  = 70005
	ErrCodeMissingFile     = 70006
	ErrCodeFileQuota       = 70007
	ErrCodeFileReferenced  = 70008

	ErrCodeInvalidCatalogID     = 11001
	ErrCodeCatalogEntryNotFound = 11002

	ErrCodeFailedToListTasks   = 12001
	ErrCodeFailedToCreateTask  = 12002
	ErrCodeFailedToUpdateTask  = 12003
	ErrCodeFailedToDeleteTask  = 12004
	ErrCodeFailedToTriggerTask = 12005
	ErrCodeTaskNotFound        = 12006
	ErrCodeTaskAlreadyExists   = 12007
	ErrCodeTaskScheduleInvalid = 12008
	ErrCodeTaskExecutorInvalid = 12009

	ErrCodeIAMUnavailable     = 13001
	ErrCodeStrongAuthRequired = 13002
	ErrCodeOwnerInactive      = 13003
	ErrCodeOwnerActive        = 13004
)
