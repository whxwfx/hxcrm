# 应用启动

`cmd/app` 加载一次配置，启动 HTTP 和后台任务，由主 goroutine 等待关停。数据库迁移完成后，应用依次启动事件总线、调度器和 HTTP。全部组件就绪后，向标准输出打印启动画面。标准输出是终端时播放进度和逐行展开的标识；不是终端时只打印最终画面。启动失败不打印该画面。服务进程不读取标准输入。

`cmd/migrate` 独立执行正向迁移，读取 `DATABASE_DSN`。它不监听 HTTP，不启动调度器。

`docs.enabled` 打开后，HTTP 进程在 `/swagger/index.html` 提供内置接口文档。关闭时这些路径不注册。

`/healthz` 提供存活检查。`/readyz` 在 2 秒超时上下文中检查消息队列、调度器和 PostgreSQL，任一依赖异常返回 HTTP 503。语言由 `restapi/middleware.Locale` 按 `lang` 或 `Accept-Language` 写入请求。

指标在 `metrics.addr` 的单独监听上。`release` 模式监听非回环地址时必须配置 `METRICS_TOKEN`。

## 使用

```sh
go run ./cmd/app ./config/data
DATABASE_DSN='postgres://...' go run ./cmd/migrate
```

按 Ctrl+C 或发送 SIGTERM 可停止服务进程。关停时先停止 HTTP 接入，再停止调度器、事件总线和消息队列，最后关闭缓存与数据库连接。启动超时与关停超时默认都是 30 秒，可用 `server.startup_timeout` 和 `server.shutdown_timeout` 覆盖。

## 启动顺序

1. 读配置并校验最小结构（server / database / cache / mq / eventbus / logger）。
2. 打开 PostgreSQL。连不上则退出。
3. 迁移：启动时执行嵌入的 `migrations/*.up.sql`。设置 `MIGRATIONS_DIR` 时改为从该目录读取。
4. 注册调度方法，并加载已启用的定时任务。
5. 注册 HTTP 路由。`/healthz` 与 `/readyz` 始终注册。`docs.enabled` 打开时再挂 `/swagger`。
6. 连接消息队列，启动事件总线并注册处理器。
7. 启动调度器。
8. 监听 `SERVER_HOST:SERVER_PORT`。`SERVER_HOST` 为空时监听所有地址。
9. 全部组件就绪后，向标准输出打印启动画面。

## 代码位置

- `intelligence.go` 装配情报来源、订阅、事件、复核和本人站内通知。000011 依赖资源目录和销售表。[测试记录](phase5-tests.md)
- `assistant.go` 装配 HXGoAI、受限证据查询、建议和确认服务。000012 引用主体、业务、商机及行动。[测试记录](phase6-tests.md)
- `pilot.go` 装配渠道、录音、队列和规则执行。000013 依赖联系人、销售任务、情报及指标模型。启动前迁移，停机取消轮询。[测试记录](phase7-tests.md)
- `commerce.go` 装配产品、报价、合同、合作、经营指标和市场分析。按顺序执行 000009、000010。[测试记录](phase4-tests.md)
- `sales.go` 装配销售模块，管理到期提醒和过期附件清理。000007、000008 在目录及主责之后执行。[测试记录](phase3-tests.md)
- `relation.go` 通过 Fx 装配品牌与关系读写、核实及路径接口。000006 迁移依赖阶段 1 资源目录。[测试记录](phase2-tests.md)
- `directory.go` 装配阶段 1 读写仓储、用例和授权路由，管理导入与过期清理循环。迁移 000004、000005 先建资源目录再建来源、批次与原始行。[测试记录](phase1-tests.md)
- `crm.go` 将 IAM 客户端绑定到三个只读接口，分别装配主责读写 Store 和用例。IAM 按请求访问，不计入进程就绪探针。
- `runtime.go` 协调服务启动结果和关停信号。全部组件启动成功后由 `banner.go` 输出就绪画面。
- `container.go` 从配置、基础设施、数据库、仓储装到用例和控制层，并管理迁移与路由。`lifecycle.go` 注册启动和关停钩子。
- `configs.go` 把聚合配置拆成组件配置。`services.go`、`events.go`、`scheduler.go` 装配共享基础设施。`services.go` 通过 `pkg/cache.Open` 打开缓存。
- `internal/app/migrates` 维护库表结构。当前仓库没有独立的 seeds 目录。初始化数据由版本化 SQL 写入。

[M01–M18 后端核查与验收矩阵](backend-audit.md)

[App 层评审清单](./checklist.md)
