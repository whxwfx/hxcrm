# 事件中心管理用例

- 契约：`internal/usecase/events.go` → `EventUseCase`
- 实现：`internal/usecase/events/management.go`（由 `usecase.NewEvent` 直接返回，无 `service` 包装）
- HTTP（authorized）：
  - `GET /api/v1/events/health`
  - `GET /api/v1/events/stats`
- 内部规格：`spec.EventHealthView` / `spec.EventStatsView`
- 对外 DTO：`response.EventHealth` / `response.EventStats`

`GetHealth` 在事件总线不可用时返回未健康快照，不把空总线伪装成运行中。`GetStats` 在读取事件日志失败时返回错误。`pending` 若无法从 MQ 取得真实积压，不得伪装成已核实的 0。

`GET /api/v1/events/stats` 是本实例的实时概览：计数在进程内累计，重启后重新从零开始；最近 50 条从本实例的事件日志文件尾部读取。当前仓库没有持久、可分页的事件历史接口。

## 发布与消费

- 示例事件：`catalog.read`，定义在 `internal/usecase/events/constants.go`
- Catalog 读取成功后由 `service/catalog.go` 发布
- `handles.RegisterAll` 消费该事件并记录日志
- Handles 不发布事件
- 传输走 `pkg/mq`：`memory` 或 RabbitMQ

`NewEvent` 同时返回 `TaskProvider`，供调度器注册 `events.health`。该方法检查事件中心是否健康，不对外暴露为 HTTP。
