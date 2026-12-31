// Package middleware 提供 REST 控制层中间件。
//
// 职责（AIDOC §8.3）：身份认证、API 权限、限流、签名、IP 检查、
// 请求追踪、异常恢复、操作记录等。需要业务能力时通过 Usecase 主包接口调用。
//
// Locale 挂载语言，Require 和 Operations 在受保护的路由上校验 IAM 会话和授权。
// JSON 请求解码在 restapi/v1/request。
package middleware
