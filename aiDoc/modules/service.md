# Service（AIDOC §12）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 12. Service

主动业务执行及流程编排，允许按领域建立子包，例如 service/catalog。负责业务校验、状态判断、业务权限、组合 Repo 和 Support、业务结果及业务事件发布。

Service 同级子包之间允许跨包协作，但只能依赖接口，不能依赖其他 Service 子包的实现。跨包协作接口定义在 `internal/usecase/service` 主包，由 App 注入具体实现。同一子包内部的协作接口仍可留在该子包。Service 可以依赖 Repo 主包、Support 能力接口、Domain、Pkg、内部事件发布契约及必要调度能力。禁止依赖其他 Service 实现、Controller、Usecase 主包、Repo 实现子包；禁止直接访问业务数据库、Redis 或外部业务 API。共享支撑能力提取至 Support，但不能仅为规避 Service 依赖规则而转移完整业务流程。

Service 通过内部事件发布契约发布业务事件，不直接访问 MQ。事务由对应 Repo 内部实现。

当前请求驱动切片是 Catalog：`internal/usecase/service/catalog.go` 读取已发布条目并发布 `catalog.read`。
