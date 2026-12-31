# server/httpserver

## 定位

HTTP 服务容器封装，基于 Gin 提供启动、通知、优雅关闭能力。

## 核心文件

- `pkg/httpserver/gin.go`
- `pkg/httpserver/access.go`
- `pkg/httpserver/option.go`
- `pkg/httpserver/interface.go`

## 关键机制

- `New(...)` 统一创建 `GinServer`，依次安装请求号、[访问日志](server-logger.md#请求追踪)和 panic 恢复中间件
- `Start()` 异步启动并通过 `Notify()` 回传错误
- `Shutdown()` 使用超时上下文优雅退出

## 配置项

- 配置来源：`config.GetServerConfig`（经 `internal/app` 转换）
- 关键参数：`host`、`port`、`readTimeout`、`writeTimeout`、`shutdownTimeout`
- 默认行为：监听失败立即返回错误
- 启动影响：HTTP 服务初始化失败阻断对外能力

## 初始化入口

- DI 装配：`internal/app/container.go`（server provider）
- 典型链路：`Provide* -> httpserver.New -> Start/Shutdown`

## 调用方

- `internal/controller/restapi`
- `cmd/*` 启动入口

## 降级与失败策略

- 初始化失败：返回错误并阻断启动
- 运行时失败：通过 `Notify()` 上报错误，触发统一退出流程
- 外部依赖失败：下游服务异常不由该层吞错，由业务 handler 处理

## 测试与验证

- `pkg/httpserver/gin_test.go` 验证监听端口冲突。
- `internal/app/logging_test.go` 验证 200、401、404、500 的访问日志和事件关联。

## 边界约束

HTTP 容器提供通用请求号、访问日志和异常恢复。业务中间件和路由由 `internal/controller` 注册。访问日志通过 Gin 上下文获取可选的业务码和操作名，无需解析响应体。
