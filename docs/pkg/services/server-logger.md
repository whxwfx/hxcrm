# 文件日志

## 定位

应用日志默认写入文件，`LOGGER_OUTPUT_PATHS` 中的 `stdout` 或 `stderr` 会同时写到对应标准流。

## 核心文件

- `pkg/logger/logger.go` 管理标准库 `log`、`slog` 和 Zap 的全局输出。
- `pkg/logger/file.go` 负责并发写入、按天切换、分卷和重启续写。
- `internal/app/logging.go` 接入 Gin、GORM、Redis 和 MySQL 驱动日志。

## 关键机制

同一路径的写入串行执行。以进程本地日期命名，跨天后的第一条记录写到新文件。默认路径依次为 `logs/app-YYYY-MM-DD.log`、`logs/app-YYYY-MM-DD.1.log`、`logs/app-YYYY-MM-DD.2.log`。重启后从当天最大编号续写。

下一条记录会超出上限时先分卷。单条记录本身超过上限时保留完整记录，独占一个文件。新文件权限为 `0600`。设置 `LOGGER_MAX_AGE_DAYS` 后，按天滚动时删除早于保留期的分卷；未设置时不删除，也不压缩。

## 配置项

启动时读取 `config/data/config.env`，同名进程环境变量优先。所有配置均可省略。

| 变量 | 默认值 | 用途 |
| --- | --- | --- |
| `LOGGER_LEVEL` | `info` | 常用级别有 `debug`、`info`、`warn`、`error`。标准库 `log.Print` 按 info 记录 |
| `LOGGER_ENCODING` | `json` | 每行一条 JSON。兼容 `console` 和 `text` 文本格式 |
| `LOGGER_OUTPUT_PATHS` | `logs/app.log` | 多个路径用英文逗号分隔。`stdout` 和 `stderr` 输出到对应标准流，可与文件路径同时使用。没有文件路径且没有标准流时回退到默认文件 |
| `LOGGER_MAX_SIZE_MB` | `100` | 单文件大小上限，正整数，单位 MiB |
| `LOGGER_MAX_AGE_DAYS` | 不清理 | 滚动文件的保留天数，正整数。超期分卷在按天滚动时删除，事件日志复用同一个值。零、空或非法值表示不清理 |

相对路径基于进程工作目录。部署样本从 `opt/server` 启动，配置为 `../../logs/app.log`。

## 初始化入口

`Runtime.StartHTTPServer` 在创建 Fx 容器前调用 `startLogging`，从 `cfg.GetLoggerConfig()` 读取参数。Fx 注入共享的 `*zap.Logger` 及其派生的 `*zap.SugaredLogger`。停机时先停止各服务，再同步并关闭文件。

## 调用方

业务组件使用 `logger.FromContext(ctx, log)` 获取带请求号和任务执行号的 Zap 实例。`pkg/logger/slog.go` 将标准库和既有框架的日志交给同一个 Zap 核心。Fx 常规事件和 Gin 调试输出按 debug 级别记录。Gin 恢复请求时只记录请求方法、路由模板和堆栈，避免将请求头、查询参数或 panic 原文写入文件。

## 事件近期记录

`pkg/logger/journal.go` 在第一个有效日志路径旁创建专用 JSON Lines 文件。默认文件名为 `logs/app.events-YYYY-MM-DD.jsonl`，分卷后为 `logs/app.events-YYYY-MM-DD.1.jsonl`。事件文件复用应用日志的大小上限，独立于应用日志级别及文本编码，避免调高级别后丢失正常的发布与消费记录。

`GET /api/v1/events/stats` 从文件尾部按日期和数字分卷号倒序读取最近 50 条有效记录，并附带本进程的累计计数。跨日、重启后文件仍可查询，进程统计重新计数。这是当前实例的实时概览。事件日志仅记录时间、事件类型、处理结果、请求号、任务执行号与耗时。每次重试单独记录。日志按实例保存，部署时应挂载持久目录，每个实例使用独立路径。历史文件的保留天数由 `LOGGER_MAX_AGE_DAYS` 控制，未设置时不删除，仍可配合部署环境的归档。

文件无法打开时事件中心启动失败。写入失败会记录应用错误并使健康检查报告异常，下一次成功写入后恢复。读取失败时统计接口返回错误。停机等待已接收的发布与消费完成，再同步关闭事件文件。

## 降级与失败策略

无效的日志参数或无法打开日志文件会阻止启动。配置加载失败时尝试按环境中的路径记录错误，文件不可写时向标准错误输出一行不含配置值的提示。运行时写入失败不会中断业务或重放丢失的记录，后续写入会再次尝试。需要监控目录权限与磁盘空间。

## 测试与验证

`go test -race ./pkg/logger ./cmd/app ./internal/app ./pkg/httpserver ./config` 覆盖分卷、跨天、重启续写、并发写入、标准输出、过期清理、全局日志和启动失败时的错误提示。

## 边界约束

每个进程使用独立的文件路径。运行期间请保留当前写入的文件，归档操作只处理已关闭的分卷。`pkg/logger` 不读取业务配置，也不依赖 `internal/`。

## 请求追踪

从响应头 `X-Request-ID` 取得请求号，在本地默认 JSON 日志中查找同一次请求。下例的 `request-123` 替换为实际请求号。

请求号只在本服务内关联日志、事件和任务，并通过响应头回传。不引入 OpenTelemetry，也没有跨服务的 trace。入站 `X-Request-ID` 必须是 8 到 64 位的字母、数字、点、下划线或连字符，不满足时服务端重新生成，不沿用客户端给出的值。

```sh
grep -F '"request_id":"request-123"' logs/app-*.log
```

- 访问日志 `HTTP request` 记录方法、路由模板、HTTP 状态、耗时（毫秒）和写入字节数。统一响应另有 `biz_code`，已登记错误可带 `error_op`。4xx 记 WARN，5xx 记 ERROR，其余记 INFO。未匹配路由统一显示 `<unmatched>`。
- 业务代码传递 `c.Request.Context()` 并使用 `slog.InfoContext` 等方法。GORM 通过 `WithContext(ctx)` 继承请求号。默认只记录慢查询和数据库错误，普通 SQL 需启用 `DATABASE_DEBUG_SQL_ENABLED=true`。无上下文的普通 `log.Print` 不会自动关联请求。
- 事件消息通过 `request_id` 和可选的 `execution_id` 关联发布、消费与重试。手动触发继承请求号，并以 info 记录开始和完成。周期触发的开始、完成和跳过记 debug，失败仍记 warn 或 error。触发接口的 `data.logId` 对应日志中的 `execution_id` 和事件面板的 `executionID`。
- HTTP 任务调用使用 `logger.DoHTTP` 记录操作名、状态和收到响应头前的耗时。请求号仅用于本地日志，不自动发给第三方。访问和对外调用日志均不采集原始 URL、凭证或正文。
