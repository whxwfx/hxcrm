# Scheduler（AIDOC §15）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 15. Scheduler

Scheduler 位于 `internal/usecase/scheduler`，与 Service、Support、Events 平级，是时间驱动执行体系，不归属于 Support，不另设 Tasks/Jobs 架构层。

提供调度能力及任务注册契约。职责包括任务注册、注销、时间调度、执行管理、运行状态、统计及生命周期。根据需要提供启停、手动触发和健康查询能力。

App 负责装配任务依赖、注册处理函数、启动和优雅停止。Scheduler 根据已注册的任务定义调度处理函数，不直接依赖 Service 具体实现；业务规则仍归对应职责。Scheduler 可依赖 Repo、Support、Domain、Pkg，不反向依赖 Usecase 主包。

Usecase 主包按外部访问需要提供任务管理接口，不要求向 Controller 暴露内部任务注册接口。通用 Cron 基础设施可放 Pkg。

用例实现 `usecase.TaskProvider`，方法 `Task() task.MethodHandler` 返回可重复调用的任务函数。App 只装配依赖、应用维护门禁和注册函数。Scheduler 负责调度和执行，不依赖具体服务。注册时用 `RegisterBuiltin` 标记内置方法，用 `RegisterMethod` 开放可配置方法。条件内置方法即使暂不可用也保留名称。内置任务改名时同步迁移已持久化的任务名和执行方法，保留启停状态与调度周期。

Cron、启停、超时、重试和并发策略保存在 `scheduled_tasks`。启动时只补齐缺失的内置条目，加载已启用条目。内置方法限同名任务且不接受外部参数。外部 API 不列出、不修改、不触发内置任务，也不能借其他任务名称绑定这些方法。管理端可配置公开方法或公网 HTTP(S) 调用，不能注入代码。并发控制限当前进程。

当前可配置方法包括 `events.health`。任务管理接口挂在 `/api/v1/tasks`。
