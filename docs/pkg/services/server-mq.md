# mq

## 定位

统一消息队列抽象，封装发布、消费与连接生命周期。只承担传输，不承载业务事件语义。

## 核心文件

- `pkg/mq/interface.go`：`MessageQueue` 与 `MQLifecycle`
- `pkg/mq/mq.go`：配置、错误和默认值
- `pkg/mq/rabbitmq.go`：RabbitMQ 发布、消费与拓扑恢复
- `pkg/mq/connect.go`、`pkg/mq/mq_connect.go`：连接、发布通道和重连
- `pkg/mq/memory.go`：进程内实现，语义与手动确认对齐

## 关键机制

- 每个连接池槽位是一条 TCP 连接加一个发布通道。发布在通道内串行，并用 publisher confirm 确认这一条消息。
- 每个消费者使用独立通道，并按 `prefetch` 限制未确认消息。处理函数 panic 时，首次投递重新入队，再次投递丢弃。
- 发布等待 `context` 的截止时间；调用方没有设置时，使用 `publish_timeout`。
- `DeclareOptions`、`ConsumeOptions` 承载队列和消费者的代理参数。`AutoAck` 由调用方按场景选择：零值是手动确认，设为 true 时用吞吐量换可靠性。
- 消息持久化发布，并打开 mandatory。路由不到队列时返回 `ErrUnroutable`。
- 连接或发布通道断开后按指数退避一直重连，重新声明已登记队列并拉起消费者。`max_retries` 只决定退避上限，不会在次数用完后放弃。
- 启动时在 `connect_timeout` 内没有可用连接，则返回错误，进程不启动。

## 配置项

- 配置来源：`config.GetMQConfig`，由 `internal/app/mq_config.go` 的 `ConvertToMQConfig` 转成 `mq.Config`
- 关键参数：`url`、`reconnect_delay`、`max_retries`、`pool_size`、`publish_timeout`、`connect_timeout`、`prefetch`
- `prefetch` 缺省为 16。`url` 为空或 `memory` 时使用进程内队列
- 启动影响：写成 RabbitMQ 后初始化失败或超时会阻断启动

## 初始化入口

- DI 装配：`internal/app/services.go` 的 `provideMQ`
- 链路：`provideMQ` → `mq.NewMQ` → `MessageQueue` / `MQLifecycle`
- `NewMemory` 直接返回进程内队列，不尝试连接 RabbitMQ

## 调用方

- `internal/usecase/events/eventbus`：`PublishSync` / `PublishToExchange` 发布，`Consume` 后由事件总线自己 Ack 或 Nack
- 停机顺序：先停事件总线，再 `MQLifecycle.Close`

## 降级与失败策略

- 初始化失败：记录日志并返回错误，启动失败
- 运行时失败：发布错误返回给调用方。确认超时表示消息可能已经进入代理，调用方按至少一次处理
- 外部依赖失败：连接在 `Close` 之前持续重连。中断期间发布失败，恢复后消费者继续工作

## 测试与验证

- `pkg/mq/memory_test.go`：手动确认、重新入队、panic 后继续消费、缓冲区超时、关闭唤醒
- RabbitMQ 连通性不在单元测试里

## 边界约束

- 业务处理留在 `internal/usecase/events`，这里只提供传输
- 消费回调里不要再假设消息只会到一次
