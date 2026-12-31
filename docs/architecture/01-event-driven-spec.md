# 事件驱动架构规范

## 1. Event 结构规范

- 统一接口与构造：`internal/usecase/events/`
  - `EventType() string`
  - `Payload() T`
  - `Meta() map[string]any`
- 统一构造：
  - `events.NewEvent(eventType, payload, meta)`
  - `events.NewAnyEvent(eventType, payload)`（或等价辅助）

## 2. 事件命名规范

- 使用点分命名：`domain.action` 或 `domain.subdomain.action`
- 新事件必须加入 `internal/usecase/events/constants.go`
- payload 优先用结构体（见 `payloads/`），禁止无约束裸 `map` 作为跨边界契约

## 3. 发布与订阅规范

- 发布入口：`events.Publisher.Publish(ctx, event)`
- 注册集中在应用启动阶段（`internal/app/lifecycle.go` 调用 `handles.RegisterAll`）
- 禁止在运行期动态散落注册
- 传输层：事件总线只通过 `pkg/mq` 序列化入队，消费后再分发；按配置选择代理或进程内队列

## 4. Handler 规范

- 仅做流程编排、payload 转换与错误边界控制
- 不写 SQL、不直连 DB/Cache 客户端
- 不依赖 Controller / UseCase 主包业务接口
- Handles **不发布**事件
- 类型转换统一走 `internal/usecase/events/handles/` 内约定辅助

## 5. 无 Modules 层

- 本仓库不设 `events/modules` 或 `usecase/modules`
- 需要多步后处理时，由 Handler 显式编排，或拆成多个可测的小函数/包，但仍属于 handles 侧实现细节
