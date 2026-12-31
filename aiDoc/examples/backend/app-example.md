# App 装配示例

从 `internal/app/container.go` 的 `fxModules` 跟踪依赖。`cmd/app` 已经加载配置，容器通过 `ProvideConfigs` 提供各组件所需配置。生产数据库由 `openDB` 打开，缓存与队列由 `ProvideServices` 构造。

## 以 Catalog 为例

1. `fxModules` 注册 `store.NewCatalogStore`、`store.NewScheduledTaskStore` 并通过 `fx.As` 绑定仓储契约，以及事件总线和调度器。
2. `usecase.NewCatalog` 接收 `repo.CatalogReader` 和 `events.Publisher`。`usecase.NewEvent` 与 `usecase.NewTask` 分别暴露事件和任务用例。
3. 迁移在 Fx 启动时执行 `runMigrate`，与 `cmd/migrate` 共用 `migrates.Apply`。
4. `v1.New` 构造 Catalog、事件和任务 API 并注入 V1，由 `restapi/v1` 按访问级别挂载。`lifecycle.go` 管理队列、事件总线、调度器和 HTTP 的启停，Fx 按启动顺序的逆序关停。

新增功能时，在 App 注入仓储、用例及 Controller，在对应的 Controller 注册入口，并将需要启停的组件接入生命周期。谁需要什么就注入什么，不另设全量依赖聚合。
