package ecode

import "net/http"

func init() {
	defineHTTP(ErrCodeIAMUnavailable, Internal, "iam_unavailable", http.StatusServiceUnavailable, "身份服务暂不可用", "Identity service unavailable")
	define(ErrCodeStrongAuthRequired, Forbidden, "strong_auth_required", "请在当前网络重新完成强认证", "Recent strong authentication on this network required")
	define(ErrCodeOwnerInactive, Precondition, "owner_inactive", "负责人不存在或已停用", "Owner missing or inactive")
	define(ErrCodeOwnerActive, Precondition, "owner_active", "负责人仍处于启用状态", "Owner is still active")
}
