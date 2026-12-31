package ecode

import "net/http"

func init() {
	define(ErrCodeInternalError, Internal, "internal_error", "服务器内部错误", "Internal server error")
	define(ErrCodeInvalidRequest, InvalidArgument, "invalid_request", "请求无效", "Invalid request")
	define(ErrCodeNotFound, NotFound, "resource_not_found", "资源不存在", "Resource not found")
	define(ErrCodeUnauthorized, Unauthenticated, "unauthorized", "未登录或登录已失效", "Not signed in or the session has expired")
	define(ErrCodeForbidden, Forbidden, "permission_denied", "没有权限", "Permission denied")
	define(ErrCodeFailedToUpload, InvalidArgument, "upload_failed", "文件上传失败", "File upload failed")
	define(ErrCodeFileReferenced, Conflict, "file_referenced", "文件正在使用，无法修改或删除", "This file is in use and cannot be changed or deleted")
	define(ErrCodeFileQuota, Conflict, "file_quota_exceeded", "个人文件存储配额不足", "File storage quota exceeded")
	define(ErrCodeMissingFile, InvalidArgument, "missing_file", "缺少文件", "File is missing")
	defineHTTP(ErrCodePayloadTooLarge, InvalidArgument, "payload_too_large", http.StatusRequestEntityTooLarge, "请求体超过大小限制", "Request body exceeds the size limit")
	define(ErrCodeRateLimited, RateLimited, "rate_limited", "请求过于频繁，请稍后再试", "Too many requests. Try again later")
	define(ErrCodeAlreadyExists, Conflict, "already_exists", "资源已存在", "Resource already exists")
	define(ErrCodeConflict, Conflict, "resource_conflict", "资源冲突", "Resource conflict")
	define(ErrCodePrecondition, Precondition, "precondition_failed", "当前状态不允许该操作", "The operation is not allowed in the current state")
}
