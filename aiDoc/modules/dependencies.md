# 依赖矩阵与执行模式（AIDOC §16 / §18）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 16. 依赖矩阵

下表为业务包允许的主要依赖，标准库和职责所需第三方库不逐项列出。允许依赖不等于必须依赖。

| 模块 | 允许依赖 |
|---|---|
| Config | Pkg、配置相关库 |
| Cmd | App |
| App | 实际装配所需组件 |
| Migrates | Entity、Pkg、数据库相关库 |
| Controller | Usecase 主包、Domain、Pkg |
| Usecase 主包 | Service、Support、Events、Scheduler、Repo、Domain、Pkg |
| Service | Service 主包、Repo、Support、Domain、Pkg、内部事件发布契约、必要调度能力 |
| Support | Repo、Domain、Pkg、其他 Support |
| Events Handles | Events 契约、Payloads、Repo、Support、Domain、Pkg |
| EventBus | Events 契约、Pkg |
| Scheduler | Repo、Support、Domain、Pkg |
| Repo 主包 | Domain、Pkg、对应实现子包 |
| Repo 实现 | Domain、Pkg、明确允许的内部实现依赖 |
| Domain | Pkg、必要基础库 |
| Pkg | 标准库、第三方库、其他 Pkg |

关键禁止项：Pkg → Internal；Domain → 业务执行/资源层；Controller → Repo 或 Usecase 实现；Repo 实现 → Repo 主包；Usecase 内部实现 → Usecase 主包；Service → 其他 Service 子包实现；Support/Handles/Scheduler → Service 具体实现；任意循环依赖。Service 子包可以依赖 `internal/usecase/service` 主包中的协作接口。App 负责装配，不因此取得业务实现职责。

## 18. 三种执行模式

```text
请求驱动：Controller → Usecase → Service / 对外 Support → Repo、Support
事件驱动：Controller / Service → 发布接口 → EventBus → MQ → 分发 → Handles → 组合处理单元
时间驱动：App 注册任务 → Scheduler → 已注册任务处理函数
```

Controller 发布必须经 Usecase 主包，Service 使用内部发布契约。Handles 不发布事件。三种执行模式共享 Repo、Support、Domain、Pkg，而不是建设三套重复的数据和能力体系。
