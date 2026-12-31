# Events（AIDOC §14）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 14. Events

Events 是独立的事件驱动执行体系，位于 `internal/usecase/events`。

```text
events/
├── event.go        # 事件机制契约，文件名为示例
├── publisher.go
├── subscriber.go
├── stats.go
├── health.go
├── payloads/
├── handles/
└── eventbus/
```

不建立额外 Modules 业务处理层。

### 14.1 主包与 Payloads

Events 主包定义 Event、EventType、Publisher、Subscriber、Handler、EventBus 等机制契约及健康统计结构。Payloads 按事件定义必要业务数据，不负责处理和发布。事件负载避免携带无关敏感信息。

### 14.2 Handles

Handles 是事件驱动的业务执行与编排单元，不是单纯消息接收器。接收事件、解析校验 Payload、组合 Repo 和 Support、调度内部处理单元，完成该事件所对应的全部处理职责并返回结果。

**Handles 不发布事件，不通过后续事件推进同一业务流程。**

例如用户注册事件可由一个 Handler 组合账号设置、安全设置、消息设置及用户资料初始化处理单元，在一次成功消费中完成。处理单元按实际职责组织在 Handles 内或复用 Repo、Support，不新增 Modules 层。

Handles 不依赖 Service 或 Usecase 主包，不直接管理数据库事务。需要原子完成的组合数据库操作由对应 Repo 实现。

一次性消费完成描述的是业务执行模型，不代表 MQ 只投递一次，也不意味着多个步骤天然处于同一数据库事务中。需按实际业务处理重复消费、幂等、部分成功及失败重试。

### 14.3 EventBus 与 MQ

EventBus 负责发布、订阅、处理程序注册、事件编解码、消息路由、分发和调用 Handler，不负责具体业务处理。底层 Pkg/MQ 负责连接、消息传输、ACK、失败重试和死信处理。Handler 返回执行结果，EventBus 向底层传递结果，不重复实现 MQ 的可靠性机制。

App 装配 EventBus、注册订阅及 Handler，启动消费并管理优雅停止。EventBus 不直接依赖具体业务处理实现。

### 14.4 发布边界

| 模块 | 规则 |
|---|---|
| Controller Handler / Middleware | 通过 Usecase 主包发布控制层事件 |
| Service | 通过内部事件发布契约发布业务事件 |
| Support | 不发布事件 |
| Events Handles | 不发布事件 |
| EventBus | 实现事件发布及传输机制 |

Scheduler 是否需要独立发布事件能力尚未确认，不擅自增加此权限。

### 14.5 健康与统计

事件中心提供健康及统计信息。参考字段：Published、Consumed、Failed、Pending、Subscribers、Healthy、Running、LastError、CheckedAt。并发读写须安全，区分本地计数和真实 MQ 积压；未知指标不得伪装成零。健康检查读取 MQ 连接与订阅队列消费者，统计快照读取本实例订阅队列的真实积压。最近 50 条记录从独立的 Zap 事件日志倒序读取，跨天、跨分卷和重启可查。只记录时间、类型、结果、请求号、任务执行号和耗时。Usecase 主包按外部需求暴露健康及统计查询，Controller 转换为安全响应。

数据库提交与消息发布之间的一致性方案留待具体功能设计；底层 MQ 重试不能自动解决消息尚未发布的丢失问题。关键业务需要明确可靠发布或补偿机制，Outbox 只是候选策略。

当前 Catalog 查询成功后发布 `catalog.read`，由 `events/handles/register.go` 的 `RegisterAll` 注册消费。健康和统计查询由 `events/management.go` 提供。
