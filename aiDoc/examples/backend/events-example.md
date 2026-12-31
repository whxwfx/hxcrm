# 事件示例（internal/usecase/events）

> 依赖约定见 [AIDOC](../../AIDOC.md) §14。实际装配入口见 `internal/app/lifecycle.go`。

健康检查由 `eventbus` 查询 MQ，统计与健康视图由 `management.go` 映射。

## Catalog 读取

`internal/app/events.go` 提供脚手架 EventBus 和 Publisher。Catalog 查询成功后发布 `catalog.read`，由 `events/handles/register.go` 的 `RegisterAll` 注册消费。传输使用 `pkg/mq`。`events/management.go` 提供健康和统计查询。队列状态未知时保留空值。

## 布局与职责（AIDOC）

```
internal/usecase/events/
├── event.go publisher.go subscriber.go stats.go health.go bus.go   # 机制契约
├── payloads/     # 事件负载，不负责处理/发布
├── handles/      # 一次消费内完成编排；不发布事件；不依赖 Service/Usecase 主包
└── eventbus/     # 传输实现，底层经 pkg/mq；不写业务
```

## 要点

1. **契约**：`Publisher` 只发布、`Subscriber` 负责订阅和取消订阅。新代码直接写 `events.Publisher`，禁止类型别名转发
2. **载荷独立定义**：事件数据放 `payloads/`，不把 entity 直接当载荷透传；载荷字段必须能 JSON 序列化（只经消息队列投递，不依赖进程内指针）
3. **发布即遗忘**：usecase 主链只调 `Publish` 或 `Emit`，主链只等必须同步的结果；Publisher 可为 nil 时退化为不发布
4. **注册才生效**：新 handler 必须在 `handles/register.go` 注册，否则永不触发

## 真实示例

```go
// events/constants.go
EventTypeCatalogRead = "catalog.read"
```

```go
// events/payloads/task.go —— 载荷
type CleanupTaskPayload struct {
    Name        string     `json:"name"`
    TriggeredAt time.Time  `json:"triggered_at"`
    CutoffAt    *time.Time `json:"cutoff_at,omitempty"`
    BatchSize   int        `json:"batch_size,omitempty"`
}
```

## 协作与契约

- 链路：`Service/经 Usecase 主包 → events.Publisher → eventbus → handles`（处理单元在 handles 内或 Repo/Support）
- Handles 不发布事件；Support 不发布事件；handler 不反向调用 controller

## 新增事件的检查清单

- [ ] 载荷定义在 `payloads/`，字段可 JSON 序列化、无多余敏感字段
- [ ] Handler 在 App 装配时注册到 EventBus
- [ ] 一次消费完成该事件全部职责，并处理幂等/重试
- [ ] 发布方 Publisher 可为 nil 的语义已注释
