# system_design.md

> 本文件是 HXCRM 架构的权威文档，以当前代码实现为准。
> 分层规范见 `docs/architecture/`；AI 协作规则见 `AGENT.MD` 与 `aiDoc/AIDOC.md`。

## 1. 系统架构总览

本仓库是**分层架构 + 事件驱动**的开发脚手架：

- 纵向分层保证职责单一、依赖单向（`controller → usecase → repo/domain`）
- 横向事件体系解耦主链与后处理（`Publisher → eventbus → handles`）
- 请求驱动切片包括身份与协作、Catalog 示例、事件管理和任务调度
- 通用技术能力沉淀在 `pkg/`，业务代码只放在 `internal/`
- IAM 统一管理身份、会话与权限，CRM 独立存储业务责任和审计，接入细节见 [M01](controller/crm.md)

### 1.1 分层总图

```mermaid
flowchart TB
    Client[Client] --> Router[restapi/router.go]
    Router --> V1["controller/restapi/v1<br/>public / authenticated / authorized / sensitive"]
    Client --> GRPC[controller/grpc]

    V1 --> UC["usecase 主包契约 + NewXxx"]
    UC --> SVC["usecase/service"]
    UC --> SCH["usecase/scheduler"]
    UC --> PUB["events.Publisher"]
    PUB --> BUS["eventbus"]
    BUS --> HDL["handles"]

    UC --> RC["repo 主包契约"]
    RC --> IAM[webapi / IAM]
    RC --> PERSISTENT["repo/persistent/store"]
    PERSISTENT --> DB[(PostgreSQL)]
    BUS --> MQ[(内存队列 / RabbitMQ)]
```

### 1.2 当前切片

| 切片 | Controller | UseCase | Repo / Domain |
| --- | --- | --- | --- |
| 身份与协作 | `middleware/access.go` 和 `v1` 受保护路由 | `service/access.go`、`service/responsibility.go` | `webapi/iam.go`、`store/responsibility.go` |
| 阶段 1 名单与目录 | `v1/resources.go` 授权路由 | `service/imports.go`、`service/import_worker.go`、`service/directory.go`、`service/person.go` | 对应的 PostgreSQL Store、实体与跨层契约 |
| 阶段 2 品牌与关系 | `v1/relation.go` 授权路由 | `service/relation.go`、`service/graph.go` | `store/relation.go`、`store/graph.go` 及对应领域模型 |
| 阶段 5 情报匹配 | `v1/intelligence.go` 动作授权 | `service/intelligence.go`、`intelligence_access.go`、`intelligence_review.go`、`intelligence_lookup.go` | `repo/intelligence.go`、同职责仓储和 `entity/intelligence.go`、`spec/intelligence.go` |
| 阶段 6 AI 助手 | `v1/assistant.go` 动作授权 | `service/assistant.go`、`assistant_access.go`、`advice.go` | `repo/assistant.go`、`store/assistant*.go`、`webapi/hxgoai.go` |
| 通信与规则 | `v1/pilot.go` 动作授权 | `service/communications.go`、`delivery.go`、`call_records.go`、`automation.go`、`rule_execution.go`、`pilot_worker.go` | `repo/pilot.go`、`store/pilot*.go`、`webapi/channel.go` |
| 阶段 4 商务运营 | `v1/commerce.go` 动作授权 | `service/quotes.go`、`contracts.go`、`cooperations.go`、`metrics.go`、`market.go` | `repo/commerce.go`、同职责仓储和 `entity/commerce.go`、`spec/commerce.go` |
| 阶段 3 销售闭环 | `v1/sales.go` 授权路由 | `service/leads.go`、`opportunities.go`、`activities.go`、`customers.go`、`workbench.go` | `repo/sales.go`、`store` 下的对应仓储及 `entity/sales.go`、`spec/sales.go` |
| Catalog 示例 | `public/catalog.go` | `catalog.go` → `service/catalog.go` | `repo/catalog.go`、`entity/catalog.go`、`spec/catalog.go` |
| 事件管理 | `authorized/events.go` | `events.go` → `events/management.go` | 无独立仓储（读 eventbus 健康/统计） |
| 任务/调度 | `authorized/tasks.go` | `task.go`、`scheduler.go` + `scheduler/` | `repo/scheduled_task.go`、`entity/scheduled.go`、`spec/task.go` |

## 2. 分层职责

| 层 | 职责 | 禁止 |
| --- | --- | --- |
| `controller` | REST 与 gRPC 分别做协议绑定、校验、DTO 映射和响应 | 直连 repo、写业务规则、import `service` 或 repo 实现子包 |
| `usecase` | 主包仅声明接口与 `NewXxx`，业务编排归 `service/` | 依赖 `gin.Context`；实现子包反向依赖主包 |
| `repo` | 数据访问契约在主包；实现默认在 `persistent/store` | 依赖 usecase/controller；发布业务事件 |
| `domain` | `entity`、`spec`、`ecode` | Entity/Spec 直接作为外部响应 |
| `app` | 唯一 Composition Root | 承载业务规则 |
| `pkg` | 零业务依赖的基础设施 | 依赖 `internal` |

访问级别：`public` / `authenticated` / `authorized` / `sensitive`；对外 URL 仍是 `/api/v1`。非公开组逐请求核验 IAM 会话。授权组还需动作与数据范围，敏感管理操作另查近期强认证。主责变更和审计在同一个数据库事务中提交。

### 2.1 导入后台处理

[阶段 1](controller/phase1.md) 的导入预览保存来源与批次，提交把批次置为 processing。App 通过 Fx 生命周期启动后台循环，调用 ImportWorker。PostgreSQL 保存状态、运行标识和分段游标。每段先校验 IAM 最新策略，再原子写入主档、版本、行结果和进度。服务退出时取消后台上下文，启动后扫描未完成批次。数据不依赖进程内队列保存。

### 2.2 关系核实与路径

[阶段 2](controller/phase2.md) 的品牌、主体、人员使用带类型的 UUID 端点。关系主表保存当前状态，每次补证、核实或结束在同一事务追加版本。历史查询按业务日期、发现时间和系统记录时间回放。鉴权同时取得关系和目录范围。仓储在分页及邻接查询前过滤不可见端点，用例按层批量读取已核实关系，限制节点数、边数并防止循环展开。当前实现使用 PostgreSQL，无需额外图数据库。

### 2.3 销售归属、沟通与提醒

[阶段 3](controller/phase3.md) 使用主体和业务目录分隔机会。线索转化、主责登记、商机和版本历史在一个事务提交。客户、商机、行动分别引用 M01 主责，当前负责人从主责读取，旧活动作者独立保留。交接清理原协作授权，停用释放也撤销范围内的协作关系。业务版本与主责版本分开校验。

[阶段 4](controller/phase4.md) 通过报价 ID、合同签约方、场所经营期间、客户业务与合作 ID 连接签约和上线。交易写入复核当前主责及业务版本，业务变更与历史同事务提交。来源行锁串行化外部标识绑定、事件去重及对账，按来源与月份保留修订。市场样本按主体去重，使用可重复读事务采集同一观察时点的事实，生成不可覆盖的快照。汇总与导出共享明细并在每次请求重新校验数据范围。

[阶段 5](controller/phase5.md) 将来源文章、归并事件与可审批版本分开存储。原文按来源和外部编号防重，组织内按机关与文号归并。录入及复核共用事件锁。发布事务核对来源、销售数据范围、主体与主责版本，提交复核意见、影响快照和按人去重的站内通知。读取影响明细时再次按目录及商机授权筛选。现行正式版根据生效与撤回时点计算，业务商机继续由 M07 推进。

[阶段 6](controller/phase6.md) 将证据读取、同步推理和人工决定分开。CRM 对工具和源数据逐项鉴权，在数据库事务外发送有限标签。保存前再次检查权限和事实。审批事务锁定建议，复核版本，复用销售任务仓储登记主责、行动和变更。人工拒绝与标记失效只更新建议和审计。

[通信与自动化](controller/phase7.md) 通过 Fx 生命周期启动轮询。已提交的情报版本和指标修订作为稳定触发源，规则执行记录和待办或待发会话原子提交。通信队列在数据库内锁定规则、许可与会话，提交未知状态后在事务外请求渠道。未知结果只查回执。不同副本可并行扫描，行锁、版本和唯一约束控制重复动作。

[跨模块核查](app/backend-audit.md)覆盖主责释放、来源及凭证核实。用例按操作获取各资源的授权范围，持久化层在同一事务校验来源与当前状态。停用清理和主责审计原子提交，保留已产生外部副作用且仍待对账的记录。

活动和项目关联分表，时间线先按可见活动分页，再批量读取可见项目、人员和附件元数据。部分关联不可见时隐藏正文。App 通过 Fx 生命周期驱动分钟级站内提醒，按接收人复查 IAM 状态、读取策略、归属和联系方式，再通过唯一键去重。当前消息通道由 PostgreSQL 收件箱提供，后台处理不继承登录会话。

## 3. 事件驱动

- 位置：`internal/usecase/events`
- 发布：`Publisher.Publish`
- 传输：经 `pkg/mq`（RabbitMQ 或内存队列）
- 消费：`eventbus` 分发到 `handles`
- 示例事件：`catalog.read`

## 4. 定时任务

用例实现 `usecase.TaskProvider`。App 注册方法。执行时机保存在 `scheduled_tasks`。当前内置方法是 `events.health`。

## 5. 装配与配置

- 入口 `cmd/app` 启动 HTTP 和后台任务
- 独立迁移入口 `cmd/migrate` 读取 `DATABASE_DSN`，只执行正向迁移
- 配置：`config/`，启动时读取 `config/data/config.env`
- 迁移：`migrations/`，执行器在 `internal/app/migrates`
- 服务进程启动时也会执行同一套幂等迁移
- 健康检查：`GET /healthz` 存活，`GET /readyz` 检查 PostgreSQL、消息队列和调度器
- `docs.enabled` 打开后，HTTP 进程在 `/swagger/index.html` 提供内置接口文档
