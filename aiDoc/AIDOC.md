# AIDOC — Go 项目架构与开发规范

> 最终确认版。本规范定义项目结构、职责、接口、依赖及开发边界。示例不代表必须实现的功能，未确认的实现策略不得作为强制要求。

## 1. 目标与原则

项目采用模块化、接口驱动、显式依赖注入的分层架构。以职责明确、依赖单向、业务与协议隔离、统一资源访问、按需抽象、可测试及可维护为目标。

本文用于新功能开发、代码生成、代码审查、项目迁移及重构。未经明确授权，不得改变既定架构或新增没有实际职责的架构层。

核心调用体系为 Controller → Usecase → Repo。Domain 提供共享数据与错误契约，Pkg 提供独立通用能力，App 负责装配和生命周期，不是业务调用的中间层。

## 2. 项目目录

```text
project/
├── aiDoc/AIDOC.md
├── config/
├── cmd/
│   ├── app/main.go
│   └── migrate/main.go
├── pkg/
└── internal/
    ├── app/
    │   └── migrates/
    ├── controller/
    │   ├── console/
    │   ├── grpc/
    │   └── restapi/
    │       ├── middleware/
    │       └── v1/
    │           ├── public/
    │           ├── authenticated/
    │           ├── authorized/
    │           ├── sensitive/
    │           ├── request/
    │           └── response/
    ├── domain/
    │   ├── entity/
    │   ├── spec/
    │   └── ecode/
    ├── repo/
    │   ├── state/
    │   ├── persistent/
    │   │   ├── store/
    │   │   ├── memory/
    │   │   ├── reader/
    │   │   ├── writer/
    │   │   └── tx/
    │   └── webapi/
    └── usecase/
        ├── service/
        ├── support/
        ├── events/
        │   ├── payloads/
        │   ├── handles/
        │   └── eventbus/
        └── scheduler/
```

Repo、Usecase 主包同时包含接口及构造函数文件；Support 主包允许定义公共能力接口。Service、Support 等实现允许按实际业务组织子包。目录树描述职责，不要求空包、空文件或每个实体都采用全部实现子包。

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

## 6. App

`internal/app` 是唯一的应用 Composition Root，使用 Uber Fx 进行依赖注入、实例装配及生命周期管理。

职责包括接收入口加载的配置，初始化基础设施，装配 Repo、Support、Service、Events、Scheduler、Usecase 对外接口及 Controller，注册路由、中间件、事件订阅和定时任务，管理服务启动及优雅停止。

通过 `fx.Provide`、`fx.Invoke`、`fx.Annotate`、`fx.As`、`fx.In` 和 `fx.Lifecycle` 按需装配。简单依赖使用构造参数，复杂依赖可使用 `XxxDeps`。同一个运行时对象对应多个接口时，保证注入正确的共享实例，不重复构造。App 可以做接口和回调适配，不编写实际业务规则或数据库查询。

装配按模块拆分。每个模块声明自己的仓储、用例和注册，HTTP API 由 App 构造后注入 V1，由容器拼进同一张 Fx 图。谁需要什么就注入什么，不另设独立装配包或全量依赖聚合。

## 7. 迁移与初始化

服务启动和迁移命令共用 `internal/app/migrates.Apply`。PostgreSQL 在同一事务内取得咨询锁，按文件名顺序执行嵌入的 `*.up.sql`，跳过回滚脚本。版本以文件名去掉 `.up.sql` 写入 `schema_migrations`。默认使用嵌入 SQL，设置 `MIGRATIONS_DIR` 时从指定目录读取。

初始化数据由版本化 SQL 写入。当前仓库没有独立的 seeds 目录。调度器另行补齐缺失的内置任务。迁移与初始化均不承担日常业务操作。

## 8. Controller

Controller 是外部协议接入层。负责请求解析、结构校验、上下文处理、内部契约转换、调用 Usecase、输出协议响应及错误转换，不负责具体业务规则。

### 8.1 REST API、gRPC 与控制台

`restapi/` 组织 Gin 路由、中间件和版本。`restapi/v1` 按访问级别注入 API，对外挂在 `/api/v1`。gRPC 与控制台仅预留。

各协议独立实现命令或处理方法、参数绑定、DTO 和输出。即使调用同一个用例，`console`、`restapi`、`grpc` 也禁止相互引用。不要通过 `controller/common` 转发，业务复用放在用例层。

App 注入用例和配置，管理共享资源和启停。业务校验、状态变更及审计编排由 Usecase 完成。

### 8.2 V1 API 分包与用例注入

`restapi/v1/` 按接口访问安全要求划分四个业务 API 实现包，而不是按业务领域划分顶层实现包。Request 与 Response 仍作为共享协议数据结构包保留。

```text
v1/
├── public/          # 公开接口
├── authenticated/   # 认证接口
├── authorized/      # 权限接口
├── sensitive/       # 敏感操作接口
├── request/
└── response/
```

| 实现包 | 访问要求 | 示例 |
|---|---|---|
| `public` | 不要求已登录身份；仍按需执行限流等公共安全措施 | 登录、注册、公开信息 |
| `authenticated` | 必须通过身份认证 | 个人资料、本人会话查询 |
| `authorized` | 身份认证及对应权限检查 | 后台用户管理、角色管理 |
| `sensitive` | 在身份认证及适用的权限检查基础上，执行对应敏感操作安全校验 | 修改密码、关键授权变更 |

四个实现包按路由所需的安全级别归类；敏感操作所需的权限、二次认证或其他安全校验按具体操作确定，不因进入敏感操作包而省略原有权限检查。包划分不代替实际中间件与业务授权。具体路由路径、二次认证机制及中间件组合按实现需求确定。

每个 Handler 按职责独立实现，构造函数只声明该处理器使用的 Usecase 主包小接口，由 App 分别注入。禁止按访问级别建总接口、总 Handler 或共享全量依赖。需要多种能力时分别传入，禁止嵌入拼成大接口。例如资料查询处理器只注入资料查询用例，会话列表处理器只注入会话查询用例。

Controller 的组合仅限于协议接入所需的接口调用和结果转换；具有业务规则、原子性要求或完整业务流程的组合操作仍由 Usecase 实现，不转移至 Controller。四个实现包不相互调用 Handler，也不绕过 Usecase 访问 Repo 或内部实现。

### 8.3 Middleware

负责身份认证、API 权限检查、限流、签名校验、IP 检查、请求追踪、异常恢复及操作记录等控制层行为。需要业务能力时通过 Usecase 主包接口调用。

挂载字段过滤时显式指定响应中的记录路径，详情通常为 `data`，分页通常为 `data.items`。记录路径不匹配或规则解析失败时禁止输出未过滤内容。行范围由用例解析并交给仓储约束查询和计数。

### 8.4 Request 与 Response

Request 定义外部参数及协议绑定；Response 定义外部字段、序列化结构、字段筛选和敏感信息隐藏。Controller 将外部请求转换为 Entity、Spec 或基础类型，再调用 Usecase；将返回结果转换为明确的外部响应。

不得直接将 Entity 或 Spec 序列化作为外部响应。Entity 没有 JSON 标签并不意味着其导出字段不会被序列化，必须明确控制输出字段。

### 8.5 访问与事件发布

Controller 统一依赖 Usecase 主包接口，可以使用 Domain 和 Pkg，不直接依赖 Repo、Service、Support、Events 或 Scheduler 的内部实现。

Controller Handler 和 Middleware 可以发布操作记录、访问记录、安全记录、限流记录等控制层事件，但必须通过 Usecase 主包提供的事件发布接口，不直接使用 Events Publisher、EventBus 或底层 MQ。普通程序日志可以直接通过 Pkg 日志能力记录。

## 9. Domain

Domain 是 Controller、Usecase、Repo 共享的内部数据及错误契约体系，仅由 Entity、Spec、Ecode 三个子包构成，不是传统 DDD 中额外的业务执行层。不反向依赖 Controller、Usecase、Repo 或 App。

### 9.1 Entity

所有落库结构体必须定义在 `internal/domain/entity`，包括关联表和审计记录。Entity 直接用作 GORM 模型，禁止在 Repo、Usecase 或 Spec 另建持久化结构体。全项目禁止类型别名（`type X = Y`），直接使用类型声明处的名字。按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。允许字段、GORM 标签、主键、索引、约束、关联、TableName、状态常量和实体自身的简单行为。

Entity 禁止定义 JSON 标签，不承担 HTTP 参数绑定职责，不负责数据库访问、缓存访问、外部 API 调用及业务流程编排。

### 9.2 Spec

Spec 是内部共享规格与数据契约，不是单纯 DTO 包。用于非持久化数据结构、内部输入输出、查询过滤、分页、批量处理、数据范围、聚合投影、统计、配置及运行时视图。按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。

业务输入通常使用 `Input`，内部结果通常使用 `View`；其他结构按语义使用 Query、Filter、Result、Scope、Config、Status、Health、Stats 等名称。简单方法必须使用 Entity 和基础类型。通用结构统一放在 `internal/domain/spec`，列表复用 `ListResult[T]`，分页复用 `PageQuery` 和内嵌列表结果的 `Result[T]`，禁止各模块重复定义同形协议。

允许定义与规格自身相关的行为：Validate、Sanitize、默认值、分页计算、GetHash、Clone、String、构造函数、泛型结果、相关常量及规格错误等。

典型规格：PageQuery、ListResult[T]、Result[T]、BatchResultView。

允许 JSON、Form、Binding、Validate、time_format 等标签；禁止 GORM 标签，不作为独立持久化模型。Spec 不直接作为外部响应。

数据范围等查询约束由 Usecase 或授权能力计算，Repo 执行。缓存键必须区分实际影响查询结果的数据范围。禁止将客户端任意 SQL 作为可信授权条件。Spec 可以表达范围、校验结构，但不执行授权决策、数据库访问或业务流程。

### 9.3 Ecode

`package ecode` 统一定义全局错误。每条错误都有类别 Kind、登记过的稳定原因 Reason，以及由登记表分配的数字码、HTTP 状态和中英文案。

类别是 `invalid_argument`、`conflict`、`not_found`、`forbidden`、`rate_limited`、`unauthenticated`、`failed_precondition`、`internal`。传输层只按类别映射协议状态。调用方使用 `E`、`New`、`Wrap`、`WrapCode`、`WrapReason` 创建错误，用 `CodeOf`、`KindOf`、`IsKind` 判断，用 `MetaOf`、`ClientText` 取对外文案。具体签名以实现为准。错误码和原因都应稳定且唯一，支持 `errors.Is` / `errors.As`。

Repo 返回资源错误，必要时转为标准错误；Usecase 根据业务语义包装或转换；Controller 提取错误码、状态及安全消息并输出协议响应。保留底层原因用于诊断，禁止泄漏数据库细节、内部路径、密钥等。Ecode 不直接输出 HTTP/gRPC 响应或实际写日志。

## 10. Repo

Repo 是业务数据和外部资源的统一访问边界，负责持久化、临时状态、查询结果缓存、外部业务 API、数据事务和相关一致性。不负责编排完整业务流程。

### 10.1 主包接口

主包按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。按调用方实际需要定义小接口。同一实体可以有多个接口。接口及方法必须按数据操作命名，禁止使用 Login、Register、ApproveOrder 等业务流程名。入参与返回值优先使用 Entity 和基础类型，通用条件与结果复用 Spec。禁止用类型别名转发这些结构。

```go
type UserReader interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
}

type UserCreator interface {
    Create(ctx context.Context, user *entity.User) error
}
```

查询和创建分别注入对应接口。禁止将二者嵌入总接口或交给集中实现承接所有职责。实现子包通过 Go 隐式接口避免反向导入 Repo 主包，由 App 装配。

### 10.2 State

保存具有独立业务语义的临时状态，例如验证码、OAuth State、登录挑战、临时凭证和风控状态。负责读取、写入、删除、TTL 及必要原子操作。State 不是数据库结果缓存；读缓存若落地，归 Persistent。

### 10.3 Persistent

持久化采用 GORM。常规读写、关联、批量操作与事务优先使用 ORM API，尽量减少手写 SQL。仅在 ORM 难以表达或有明确性能依据时局部使用参数化 SQL，并说明原因。禁止拼接用户输入。GORM 实现平铺在 `persistent/store`。开发与测试用的进程内实现平铺在 `persistent/memory`。

有原子性要求时在 Repo 内使用事务。涉及缓存时在提交后失效，回滚不失效。

### 10.4 Store

默认使用单个 Store 结构体，直接持有 GORM 连接，只负责本职责的数据操作。确有缓存回源、读写复用或复杂事务协调需求时，才按需组合下述组件。禁止为凑齐目录增加空转发层。

### 10.5 Reader

负责纯数据库查询：单条、多条、分页、过滤、排序、统计、关联预加载、数据范围执行。可以为无状态实现，方法接收 ctx 和 `*gorm.DB`，从而使用调用方提供的事务连接。不读写缓存，不管理事务生命周期。

### 10.6 Writer

负责单实体写入，包括创建、更新、删除、恢复、状态更新及同类实体批量写入。允许使用事务；与 Tx 的区别是操作职责及实体范围，而不是是否使用事务。涉及缓存时登记提交后失效。

### 10.7 Tx

负责与主要实体相关的多实体组合数据操作，例如创建用户及安全设置、删除用户及关联数据。直接使用 GORM 完成组合操作，不依赖 Reader 或 Writer，负责事务及提交后相关缓存失效。

事务边界收敛在 Repo。Usecase、Support、Handles 不直接控制数据库事务，不暴露通用 Transactor/UnitOfWork，不建立仅用于跨实体事务控制的聚合 Repo 接口。需要原子完成的多实体操作归属最合适的主要实体 Repo，以具有明确语义的方法暴露。

### 10.8 Cached

负责 read-through 缓存、缓存命中、未命中查询、缓存写入、TTL 及事务上下文协调。组合 Reader、CacheKey 与数据库连接。通过事务上下文取得适当连接，避免读取不符合事务语义的旧缓存或写入未提交的共享缓存。当前仓库没有落地 `persistent/cached`。

### 10.9 CacheKey

统一定义实体键、查询键、列表键、失效 Pattern 及关联实体失效范围。不实际读写缓存。缓存键应完整区分分页、排序、过滤、数据范围等影响结果的参数，避免碰撞或权限串用。当前仓库没有落地缓存键包，也不保留空的 `cachekey` 目录。

示例：`user:Get:{id}`、`user:GetByEmail:{email}`、`user:List:{queryHash}:{filterHash}`。

### 10.10 事务与缓存协调

需要事务时由仓储使用 GORM 管理。当前 Catalog 与任务仓储在 Store 内直接使用 GORM。当前没有独立的事务缓存协调包。

数据库为事实来源；提交成功后失效相关缓存，回滚不应发布错误提交结果，不将未提交数据写入共享缓存。由执行写入的 Store 或拆出的 Writer/Tx 登记失效，避免重复。按实际可靠性需求处理失效失败、并发旧值回填及 Redis 故障；不得把尚未验证的基础设施行为描述为已实现保证。

### 10.11 Persistent 依赖白名单

```text
store  → writer, tx, reader（均可选）
memory → store（仅复用共享类型与错误哨兵）
writer / tx / reader → 不依赖其他 Persistent 实现子包
```

`cached` 通过窄接口接收查询和缓存依赖。按需拆分时，允许 `cached → reader, cachekey`，以及 `writer`、`tx` 对 `cachekey` 的依赖。

各包可以按职责使用 Domain、Pkg 和必要第三方库。禁止任意交叉依赖、循环依赖及实现子包反向依赖 Repo 主包。这里的明确组合关系是允许的内部依赖，不是所有子包绝对互不导入。

### 10.12 WebAPI

负责外部业务资源访问，如 LLM、OCR、支付、短信、邮件、OAuth 等外部 API。承担协议适配、请求构造、响应解析、外部认证、错误处理、流式响应解析及必要的数据转换。业务供应商选择、动态配置及运行时实例管理归 Support；完整业务规则归 Service；通用网络、加密和签名基础能力归 Pkg。

## 11. Usecase

Usecase 是业务执行及能力管理层，由 Service、Support、Events、Scheduler 四个平级子包组成。主包只声明面向调用方的接口和 New 构造函数。实现、依赖结构和业务规则留在各职责子包。Service 和 Support 内部使用各自定义的窄接口，App 负责装配和实例共享。

### 11.1 对外接口

按独立业务职责定义小接口和对应实现。主包按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。禁止多个职责共用大接口、嵌入组合成总接口，或把拆开的接口集中到同一个大 Service。每个实现分别声明并注入实际所需依赖，不共享全量 Deps。

构造函数采用 NewAuth、NewSession、NewUser、NewCaptcha 等名称并返回对外接口，具体实现构造函数按实现语义命名。复杂依赖可采用 XxxDeps，简单依赖直接传参。

Service、Support、Events、Scheduler 不得反向依赖 Usecase 主包。主包可通过 Go 隐式接口直接返回实现，不为形式统一建立无意义转发层。

### 11.2 协议隔离

接口优先使用 Entity 和基础类型，按需使用 Spec、通用标准库类型、context.Context、集合、泛型结构及标准 error。禁止用类型别名转发 Spec、Entity 或子包类型。不直接依赖 Cobra Command、Gin Context、HTTP Request、HTTP ResponseWriter、gRPC 生成的 Request/Response、Controller DTO 等传输层对象。

文件上传和流式处理优先使用 io.Reader、io.Writer 或内部 Spec；具体契约根据需要确定。Controller 负责协议转换，Usecase 负责业务校验。简单场景可以直接使用基础类型或 Entity，不强制额外 Input/View。

## 12. Service

主动业务执行及流程编排，允许按领域建立子包，例如 service/catalog。负责业务校验、状态判断、业务权限、组合 Repo 和 Support、业务结果及业务事件发布。

Service 同级子包之间允许跨包协作，但只能依赖接口，不能依赖其他 Service 子包的实现。跨包协作接口定义在 `internal/usecase/service` 主包，由 App 注入具体实现。同一子包内部的协作接口仍可留在该子包。Service 可以依赖 Repo 主包、Support 能力接口、Domain、Pkg、内部事件发布契约及必要调度能力。禁止依赖其他 Service 实现、Controller、Usecase 主包、Repo 实现子包；禁止直接访问业务数据库、Redis 或外部业务 API。共享支撑能力提取至 Support，但不能仅为规避 Service 依赖规则而转移完整业务流程。

Service 通过内部事件发布契约发布业务事件，不直接访问 MQ。事务由对应 Repo 内部实现。

## 13. Support

Support 是与项目内部资源、配置或运行环境相关的可复用业务支撑能力及运行时管理体系。可以组合 Repo、Domain、Pkg 及其他 Support 能力，不依赖 Service，不发布事件，不承担完整业务流程编排。

### 13.1 与 Pkg 的边界

Pkg 提供独立算法及基础设施，Support 使用内部数据或 WebAPI 将这些能力组合成项目可用的能力。例如：Pkg 提供文本处理、Hash、图形验证码生成算法；Support 提供结合内部状态的验证码校验、用户凭证校验、支付渠道运行时等。无需将所有 Pkg 能力包装成 Support。

### 13.2 目录与接口

Support 主包允许定义公共能力接口，子包负责具体实现，例如 support/captcha.go 与 support/captcha/。按职责提供小接口和独立实现，禁止汇总成大接口。不同消费者可以依赖同一运行时实例的不同能力视图。

### 13.3 三种内部依赖方式

1. 消费方定义本地最小接口，由 App 注入 Support 实现。
2. Support 主包定义公共能力接口，子包实现，App 注入，Service 等消费者依赖该接口。
3. 消费方直接依赖 Support 子包提供的能力接口，由 App 注入具体实现。

三者均允许，按职责和实际复用需要选择，不强制统一。不得依赖 Usecase 主包实现内部能力复用，不得形成循环依赖。

### 13.4 对外能力

纯内部能力不要求在 Usecase 主包定义接口。需要对外访问时，Usecase 按职责分别暴露所需能力，必要时提供适配。内部和外部接口不要求一致。无需额外 Service 转发层。

### 13.5 动态配置与运行时

Support 管理支付、OAuth、短信、邮件、LLM 等需要管理端动态配置的能力。App 装配管理对象，Support 通过 Repo 加载配置，根据有效配置创建真实运行时；未配置时能力不可用，并返回明确错误。管理端通过 Controller → Usecase 管理接口配置能力；Support 持久化配置、更新运行时、管理启停和释放资源。

同一运行时对象可以提供配置、状态和执行等接口，App 应保证实例共享。非核心能力不可用通常不应阻止整个应用启动。状态枚举、热更新失败回滚、多实例同步等按实际实现需求确定，不预设为已实现功能。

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

## 15. Scheduler

Scheduler 位于 `internal/usecase/scheduler`，与 Service、Support、Events 平级，是时间驱动执行体系，不归属于 Support，不另设 Tasks/Jobs 架构层。

提供调度能力及任务注册契约。职责包括任务注册、注销、时间调度、执行管理、运行状态、统计及生命周期。根据需要提供启停、手动触发和健康查询能力。

App 负责装配任务依赖、注册处理函数、启动和优雅停止。Scheduler 根据已注册的任务定义调度处理函数，不直接依赖 Service 具体实现；业务规则仍归对应职责。Scheduler 可依赖 Repo、Support、Domain、Pkg，不反向依赖 Usecase 主包。

Usecase 主包按外部访问需要提供任务管理接口，不要求向 Controller 暴露内部任务注册接口。通用 Cron 基础设施可放 Pkg。

用例实现 `usecase.TaskProvider`，方法 `Task() task.MethodHandler` 返回可重复调用的任务函数。App 只装配依赖、应用维护门禁和注册函数。Scheduler 负责调度和执行，不依赖具体服务。注册时用 `RegisterBuiltin` 标记内置方法，用 `RegisterMethod` 开放可配置方法。条件内置方法即使暂不可用也保留名称。

Cron、启停、超时、重试和并发策略保存在 `scheduled_tasks`。启动时只补齐缺失的内置条目，加载已启用条目。内置方法限同名任务且不接受外部参数。外部 API 不列出、不修改、不触发内置任务，也不能借其他任务名称绑定这些方法。管理端可配置公开方法或公网 HTTP(S) 调用，不能注入代码。并发控制限当前进程。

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

## 17. 数据及接口规范

| 类型 | 位置 | 用途 |
|---|---|---|
| Entity | Domain/Entity | 内部实体和持久化模型 |
| Input/View/Query/Filter/Result/Scope | Domain/Spec | 内部共享数据契约 |
| Request/Response | Controller | 外部协议输入输出 |
| Payload | Events/Payloads | 事件数据 |
| 任务契约 | Scheduler | 调度定义及处理函数 |

| 类型 | GORM 标签 | JSON 标签 | 请求绑定 |
|---|---|---|---|
| Entity | 允许 | 禁止 | 不承担 |
| Spec | 禁止 | 允许 | 按需允许 |
| Request | 不使用 | 按需允许 | 允许 |
| Response | 不使用 | 按需允许 | 不承担 |
| Payload | 不承担 | 按需允许 | 不承担 |

Controller、Usecase、Repo 按职责拆分接口、实现和依赖。Repo 接口及方法按数据操作命名，业务动作由 Usecase 表达。构造函数使用 New 前缀。依赖显式传入，不在业务实现中随意构造其他业务模块；自身负责的动态运行时对象可由对应 Support 创建。全项目禁止类型别名，跨层直接使用 `entity`、`spec` 或原声明包中的类型名。

## 18. 三种执行模式

```text
请求驱动：Controller → Usecase → Service / 对外 Support → Repo、Support
事件驱动：Controller / Service → 发布接口 → EventBus → MQ → 分发 → Handles → 组合处理单元
时间驱动：App 注册任务 → Scheduler → 已注册任务处理函数
```

Controller 发布必须经 Usecase 主包，Service 使用内部发布契约。Handles 不发布事件。三种执行模式共享 Repo、Support、Domain、Pkg，而不是建设三套重复的数据和能力体系。

## 19. 通用开发规范

- Context：请求、业务、数据及外部调用正确传递 context.Context；不得无理由替换已有上下文；按执行边界处理超时、取消及事务上下文。
- 校验：Controller 校验协议结构，Spec 校验数据规格，Usecase 校验业务规则，Repo 执行数据约束。
- 日志：统一日志基础设施，保留必要上下文和原因，避免重复记录，禁止明文密码、令牌及密钥泄露。
- 并发：共享运行时、动态配置、事件统计、调度状态应线程安全；运行时切换应考虑正在执行的调用及资源释放。
- 安全：控制层处理认证及 API 权限，Usecase/Support 负责业务授权与数据范围，Repo 执行查询约束，Response 筛选字段；不依赖前端隐藏按钮作为授权保证。
- 测试：覆盖 Pkg、Domain、Repo、Support、Service、Events、Scheduler、Controller 及 App 的关键成功和失败场景，必要时进行真实 PostgreSQL、Redis、RabbitMQ 集成测试。

## 20. AI 开发及重构约束

开发前阅读本规范和现有代码，确定职责归属、接口、依赖、可复用能力、装配变化以及事务、缓存、事件和生命周期影响。

不得擅自新增独立 Application、Infrastructure、Ports、Contracts、Manager、Provider、UnitOfWork、Tasks、Jobs、Events Modules 或无职责 Facade 等架构层。内部对象名称若确有实际职责，不受名称本身限制。

禁止大接口（包括嵌入组合）、集中实现和共享全量依赖；禁止强制每个实体使用缓存或全部 Persistent 子包；禁止强制 Support 对外暴露、强制 Pkg 经 Support 包装或为接口而添加无实际职责的转发；禁止将未确定的分布式机制提前作为强制架构。

严格遵守依赖矩阵、业务资源访问边界、协议隔离、事件发布限制和 Repo 事务边界。

如果任务仅要求目录移动、模块整合或重构，不擅自修改业务逻辑、数据结构、API 契约、技术组件或功能。只进行必要的文件移动、包引用及装配调整。发现缺陷单独报告，未经要求不混入业务修复。

完成代码修改后按实际环境验证：

```bash
gofmt -w <改动的 Go 文件>
go vet ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...
go test -mod=readonly -count=1 ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...
go build ./cmd/... ./config/... ./internal/... ./pkg/... ./migrations/...
# 涉及并发时按需执行
go test -race -mod=readonly -count=1 ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...
```

不要在仓库根执行 `./...`，该通配会扫进 `frontend/`。需要数据库时用 `make test-backend-db` 或 `./scripts/test-backend.sh --with-db`。

未执行的验证不得宣称通过；明确报告阻塞、失败和剩余风险。

## 21. 强制约束与待定策略

已确认的架构约束包括：整体目录；V1 按公开、认证、权限、敏感操作四类实现分包，各实现按需分别注入 Usecase 主包接口；App/Fx 装配；三层调用体系；Domain 三子包；Entity 与 GORM 模型统一且无 JSON 标签；Spec 无 GORM 标签；Entity/Spec 不直接对外返回；全项目禁止类型别名；Repo 按数据操作定义小接口，默认单 Store 使用 GORM；Repo 内部事务及按需缓存；Usecase 主包对外且内部不反向依赖；协议隔离；Service、Support、Events、Scheduler 平级；Support 三种依赖方式与按需对外封装；Support 动态运行时；Controller 经 Usecase 发布事件；Service 发布业务事件；Support 和 Handles 禁止发布事件；Handles 组合处理单元完成消费；底层 MQ 负责 ACK、重试、死信；Scheduler 提供调度及任务注册；Pkg 独立；禁止循环依赖。

以下为待定实现策略，不作为已经选定的技术方案：缓存 TTL、失效失败补偿、并发回填保护、数据库与 MQ 一致性及 Outbox 选型、事件重试具体策略、动态运行时状态及失败回滚、多实例配置同步、分布式任务协调、Scheduler 独立事件发布权限、具体接口签名及实现文件组织。

## 22. 最终总结

- Controller 通过 REST、gRPC 和控制台三个并列的协议入口调用同一套 Usecase 主包接口。
- Usecase：统一对外业务及能力入口。
- Service：主动业务流程。
- Support：组合内部资源与独立能力，管理运行时。
- Events：事件驱动执行，Handles 在一次消费内完成处理。
- Scheduler：时间驱动执行与任务注册。
- Repo：统一资源访问、事务及按需缓存。
- Domain：共享实体、规格和错误契约。
- Pkg：独立通用能力及基础设施。
- App：统一装配与生命周期。

以明确职责、单向依赖和按需抽象为核心，不因形式统一而增加无实际价值的架构层。本文件是设计规范，不代表现有代码已经符合全部要求或通过运行验证。
