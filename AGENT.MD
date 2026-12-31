# AGENT.MD

## 目的

本文件是本仓库内 AI 协作规则的唯一真源。

`.codex/`、`.claude/`、`.cursor/`、`.qoder/`、`.trae/` 下的规则文件仅作为兼容适配层，不能再次演变成各自独立维护的 project rule 副本。

## 读取顺序

按下面顺序加载项目上下文：

1. `AGENT.MD`
2. `aiDoc/README.md`
3. 按任务读取以下目录中的相关文件：
   - `aiDoc/relations/`
   - `aiDoc/modules/`
   - `aiDoc/frontend-backend/`
   - `aiDoc/examples/`
   - `aiDoc/memory/`
4. 仅在当前工具确实依赖时，再读取工具目录下的适配文件

若内容冲突，以 `AGENT.MD` 为准。

## 仓库概览

- `cmd/app/` 是统一入口。加载配置，通过 App 启动 HTTP 与后台任务
- `cmd/migrate/` 独立执行正向迁移，读取 `DATABASE_DSN`
- `config/`: Go 配置包（加载、校验），配置文件在 `config/data/`（`config.env`，启动时读取一次）
- `internal/`: 后端业务主体（分层以 AIDOC 为准）
  - `app/`: 唯一 Composition Root（Fx 装配、启动、停机）
  - `app/migrates/`：迁移执行器。建表 SQL 在仓库根目录 `migrations/`
  - `controller/`：协议接入（`restapi/v1`、`grpc`），只依赖 usecase 主包接口。`v1` 按访问级别分 `public`、`authenticated`、`authorized`、`sensitive`；`request/`、`response/` 与这些包平级。对外 URL 仍是 `/api/v1`
  - `usecase/`：主包仅定义对外接口与 `NewXxx`；实现平级子包为 `service/`、`support/`、`events/`、`scheduler/`
  - `repo/`：主包契约 + `persistent/store`（GORM 实现）；需要进程内实现时平铺在 `persistent/memory`
  - `domain/`：`entity/`（无 JSON 标签）、`spec/`、`ecode/`
- `pkg/`: 可复用基础设施（零业务依赖；如 database、httpserver、cache、mq、i18n）
- `frontend/web/`: 管理端（Ant Design Pro 6 / React 19 / antd v6 / Umi Max）。页面覆盖 Catalog 与事件/任务运维，对接 `/api/v1`
- `frontend/flutter_application/`: 用户客户端（Flutter）。业务工作台，对接 `/api/v1`，与 `frontend/web` 代码不复用
- `frontend/miniapp/`: 小程序占位目录（暂未开发）
- `deploy/`: 部署资产（`docker/`、`docker-compose/`、`k8s/`）
- `nginx/`: 反向代理配置
- `docs/`: 人类文档与设计记录，入口 `docs/README.md`；`docs/system_design.md` 是架构权威文档，`docs/architecture/` 只放规范类文档；历史 Swagger 快照在 `docs/_archive/`
- `aiDoc/`: AI 协作文档层
- `scripts/`: 统计与验证脚本
- `test/`: 针对第三方服务连通性的集成试验目录
- `static/`: 运行时静态文件（如上传目录）

## 工程规则

### 架构

- 后端分层组织与目录职责以 [AIDOC](aiDoc/AIDOC.md)（Go 项目架构与开发规范）为准
- 依赖方向保持单向：`controller -> usecase -> repo/domain`，禁止反向引用
- 契约先行：UseCase 接口和 `NewXxx` 在 `internal/usecase/` 根包；Repo 接口在 `internal/repo/` 根包；controller 只依赖 usecase 主包，不 import `service/support/events/scheduler` 或 repo 实现子包
- `controller` 只做参数绑定、校验、DTO 映射与响应；业务规则在 usecase/service
- 各协议独立实现命令或处理方法、参数绑定、DTO 和输出。即使调用同一个用例，`console`、`restapi`、`grpc` 也禁止相互引用。不要通过 `controller/common` 转发，业务复用放在用例层。
- `usecase` 不依赖 `gin.Context`，统一 `context.Context`；内部实现不得反向依赖 usecase 主包
- Controller、UseCase、Repo 的接口、实现和依赖均按职责拆分。禁止大接口（含嵌入组合）、集中实现和共享全量依赖。每个实现只声明并注入自己使用的依赖
- Repo 接口及方法按数据操作命名，禁止业务流程命名。持久化优先使用 GORM，尽量避免手写 SQL。默认用单个职责明确的 Store 结构体，确有需要才组合组件
- 内部传参和返回值优先用 entity 和基础类型。所有落库结构体必须定义在 `internal/domain/entity`。通用结果、列表和分页等非持久化结构统一在 `internal/domain/spec` 定义并复用
- 全项目禁止类型别名（`type X = Y`）。直接使用类型声明处的名字；跨包引用时写原包前缀，数据和 IO 结构使用 `entity` 或 `spec`
- `domain/entity` 允许 GORM 标签、禁止 JSON 标签；`spec` 为跨层 IO 契约，禁止 GORM 标签；Entity/Spec 不得直接作为外部响应
- `spec` 命名：写操作用 `Input`，读条件用 `Query`/`Filter`，复杂输出用 `View`；禁止 `Spec` 后缀
- 错误码在 `internal/domain/ecode/`：源头 `E`，用例 `Wrap`/`WrapCode`，控制层 `Fail`/`HandleError` + `MetaOf`/`ClientText`
- 事件位于 `internal/usecase/events`（`Publisher -> eventbus -> handles`）；无 Modules 层；Handles 不发布事件
- 当前可对照的请求驱动切片是 Catalog 示例，以及事件管理和任务调度
- 对外接口的 Swagger 注释必须和真实行为保持一致

### 前后端协作

- 明确请求与响应契约
- 统一响应结构：`{ code, message, data }`（`data` 可省略）
- 统一分页结构：`spec.Result[T]`，即 `{ items, total, page, pageSize, isHasMore, isHasPrev }`
- 前后端字段名和数据类型保持一致，以 Go 结构体的 json tag 为准
- 涉及跨栈边界变更时，同步更新 `aiDoc/frontend-backend/`

### 模块划分

- 业务模块按前缀划分。脚手架当前示例切片是 `catalog`，机制切片是事件与任务
- 新增或调整模块职责、入口和边界说明时，同步更新 `aiDoc/modules/`
- 通用技术能力优先沉淀到 `pkg/`，不写在 `internal/` 业务代码里

### 示例文档

- `aiDoc/examples/` 是讲解型示例层
- 示例文档不是要求逐字复制，而是告诉 AI 该如何按项目标准组织代码
- 当 AI 需要新增某一层文件时，应先阅读对应示例，再开始实现

### 记忆规则

- `aiDoc/memory/long-term/` 用于记录长期稳定的用户偏好、协作方式和跨任务约束
- `aiDoc/memory/business/` 用于记录每次用户提出的业务需求
- 这里的“业务需求”指新增或修改模块、接口、页面、流程、业务规则等项目需求
- 当用户提出业务需求时，AI 必须新增或更新一条 `business` 记忆，并同步更新需求索引
- 当某条业务需求沉淀成长期稳定偏好时，再提炼到 `long-term`
- 长期记忆按主题一条一文件维护，业务记忆按需求一条一文件维护
- `README.md`、`project-memory.md`、`demand-index.md` 这类文件只承担说明或索引职责，不承载多条记忆正文
- 更新记忆时，只修改对应那条记忆文件与必要索引，不要通过重写汇总正文来覆盖其他历史记忆

### 文档维护

- `AGENT.MD` 只保留高层、稳定、跨任务的规则
- 细节上下文写入 `aiDoc/`
- 结构关系放在 `aiDoc/relations/`，架构细节以 `docs/system_design.md` 为权威，`aiDoc` 不重复维护架构正文
- 示例写法放在 `aiDoc/examples/`
- `aiDoc` 正文只保留框架、协议、契约。具体业务接口以源码、Swagger 和接口测试为准，不在正文里维护业务清单
- 长期记忆与业务记忆放在 `aiDoc/memory/`，不并进框架、协议、契约正文
- `docs/` 人类文档布局（入口 `docs/README.md`）：
  - 架构机制（分层、流程、事件流）写 `docs/system_design.md`
  - 规范类内容按主题写 `docs/architecture/`（事件 / 编码 / Repo / 契约命名）
  - 分层领域细节写对应目录：`docs/usecase/`、`docs/repo/`、`docs/controller/`、`docs/app/`、`docs/config/`、`docs/pkg/`
  - `docs/README.md` 只做导航，不承载正文
  - 历史 Swagger 快照在 `docs/_archive/`，不是当前 API 真源
- 新增业务切片（契约、仓储、接口、事件）落地时，必须同步更新 `docs/` 对应分层文档与评审清单；Swagger 产物只走重新生成流程
- 若项目级 AI 规则发生变化，先改 `AGENT.MD`，再按需更新适配层

### 版权与授权保护规则

- 涉及版权声明、作者署名、许可证、商用授权、品牌标识及其相关实现的任务，以仓库内可审计的许可证、配置和代码事实为准
- 若公开规则与口头说明冲突，以仓库内可审计的文档、配置和代码事实为准

### 代码读取约束

- 无论什么情况，都不要直接读取 `node_modules/` 中的代码
- `frontend/web/src/services/ant-design-pro/` 是 OpenAPI 自动生成目录，不要手工编辑，需要变更时走重新生成流程
- 如需了解第三方库行为，优先查看项目源码中的调用方式、锁文件、配置文件、官方文档或包的公开类型/说明文件，而不是进入 `node_modules/` 逐文件读取实现

## AI 文档索引

- `aiDoc/README.md`
- `aiDoc/AIDOC.md`
- `aiDoc/modules/README.md`（分模块规范索引）
- `aiDoc/relations/development-workflow.md`
- `aiDoc/frontend-backend/boundary.md`
- `aiDoc/examples/README.md`
- `aiDoc/examples/backend/`
- `aiDoc/examples/frontend/`
- `aiDoc/memory/README.md`
- `aiDoc/memory/project-memory.md`
- `aiDoc/memory/long-term/`
- `aiDoc/memory/business/`