# 基础设施与装配（AIDOC §3 Config / §4 Cmd / §5 Pkg / §6 App / §7 迁移与初始化）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 3. Config

`config/` 同时负责静态配置文件和配置加载代码，采用 Viper。职责包括配置结构、默认值、环境变量绑定、解析和启动校验。HTTP、gRPC、数据库、Redis、MQ、日志等基础设施参数属于静态配置。

动态业务配置（如支付、OAuth、短信、邮件、模型供应商）由对应 Support 管理，通过 Repo 持久化，不强制写入启动配置文件。密钥不得以明文提交到代码仓库。

## 4. Cmd

`cmd/app/main.go` 读取配置目录参数，调用 `config.New` 后通过 `app.NewRuntime` 启动 HTTP 与后台任务，主 goroutine 等待关停。仓库根目录下使用 `go run ./cmd/app config/data`。入口不承担装配、路由或业务流程。

`cmd/migrate` 运行 `migrates.RunCLI`，直接读取 `DATABASE_DSN`，执行正向迁移后退出。服务入口没有运维子命令。

## 5. Pkg

Pkg 是独立于项目业务的通用能力及基础设施集合，不依赖 Internal 下的任何模块。它可以依赖标准库、第三方库和其他通用 Pkg，并接受外部传入的配置和依赖。

典型能力包括文本处理、Hash、密码哈希算法、加密、签名、ID、随机数、通用网络客户端、国际化、日志、数据库连接、Redis、RabbitMQ 和通用 Cron 基础设施。Pkg 可以包含有状态基础设施，并非只能包含纯函数；但不得感知项目内部业务表、实体、业务规则或从业务数据库读取配置。

Controller、Usecase、Repo 等均可直接使用 Pkg 通用能力，无需经 Support 包装。禁止借助 Pkg 的数据库、缓存或网络客户端绕过 Repo 的业务资源访问边界。

`pkg/logger` 统一管理应用文件日志。App 在 Fx 创建前接入进程日志和框架日志，所有服务停止后关闭文件。控制台命令结果、审计事件和任务执行记录保留各自的用途。

`pkg/httpserver` 在恢复中间件外层记录请求结果。业务日志通过 `context.Context` 继承请求号，通过 Zap 统一输出。事件总线传递请求号和可选的任务执行号，任务和消费者自行管理取消与超时。

## 6. App

`internal/app` 是唯一的应用 Composition Root，使用 Uber Fx 进行依赖注入、实例装配及生命周期管理。

职责包括接收入口加载的配置，初始化基础设施，装配 Repo、Support、Service、Events、Scheduler、Usecase 对外接口及 Controller，注册路由、中间件、事件订阅和定时任务，管理服务启动及优雅停止。

通过 `fx.Provide`、`fx.Invoke`、`fx.Annotate`、`fx.As`、`fx.In` 和 `fx.Lifecycle` 按需装配。简单依赖使用构造参数，复杂依赖可使用 `XxxDeps`。同一个运行时对象对应多个接口时，保证注入正确的共享实例，不重复构造。App 可以做接口和回调适配，不编写实际业务规则或数据库查询。

装配按模块拆分。每个模块声明自己的仓储、用例和注册，HTTP API 由 App 构造后注入 V1，由容器拼进同一张 Fx 图。谁需要什么就注入什么，不另设独立装配包或全量依赖聚合。

`internal/app/container.go` 的 `fxModules` 绑定 Catalog、事件和任务，并调用 `internal/app/crm.go` 装配 IAM 适配器及主责读写。`internal/app/directory.go` 按职责装配资源目录和导入服务，后台循环由 Fx 负责启停。

## 7. 迁移与初始化

服务启动和迁移命令共用 `internal/app/migrates.Apply`。PostgreSQL 在同一事务内取得咨询锁，按文件名顺序执行嵌入的 `*.up.sql`，跳过回滚脚本。版本以文件名去掉 `.up.sql` 写入 `schema_migrations`。默认使用嵌入 SQL，设置 `MIGRATIONS_DIR` 时从指定目录读取。

初始化数据由版本化 SQL 写入。当前仓库没有独立的 seeds 目录。调度器另行补齐缺失的内置任务。迁移与初始化均不承担日常业务操作。

资源关系的装配入口为 `internal/app/relation.go`。读写、核实与路径查询分别注入小接口，和目录模块共用 PostgreSQL 连接。

销售装配入口为 `internal/app/sales.go`。提醒处理由 Fx 负责启停，按接收人使用最新策略，周期去重依赖 PostgreSQL。

`internal/app/commerce.go` 通过 Fx 分别装配商务与分析用例。事件接入和核对共用来源锁，报表采集使用可重复读事务。

情报装配入口为 `internal/app/intelligence.go`。复核与站内通知在同一数据库事务提交，当前版本按查询时点计算。

助手由 `internal/app/assistant.go` 装配，推理适配器在 `internal/repo/webapi`。外部请求在数据库事务外完成，人工确认时将建议状态与销售行动一并提交。

通信与规则轮询由 `internal/app/pilot.go` 随 Fx 启停，执行前按原用户重取授权。渠道请求在事务外发起，同一请求标识用于防重和对账。

跨资源清理在管理授权的组织范围内共用事务。待执行工作和已产生外部效果的记录分开处理，避免重放。参见[跨模块验收](../../docs/app/backend-audit.md)。
