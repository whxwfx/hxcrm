# HXCRM

基于现有 Go 脚手架开发的 CRM。后端已包含 IAM 实时鉴权、主责交接、[阶段 1 名单与资源目录](docs/controller/phase1.md)、[阶段 2 品牌与关系](docs/controller/phase2.md)、[阶段 3 销售闭环与工作台](docs/controller/phase3.md)、[阶段 4 商务运营](docs/controller/phase4.md)、[阶段 5 情报与订阅](docs/controller/phase5.md)、[阶段 6 AI 助手](docs/controller/phase6.md) 和 [M16 通信中心与 M17 规则自动化](docs/controller/phase7.md)。[阶段 0 接入与演练](docs/controller/crm.md) 说明了环境变量、权限和测试方式。

请求沿 `controller → usecase → repo` 同步完成；后处理经事件中心异步执行。通用基础设施在 `pkg/`，业务代码在 `internal/`。

对外 HTTP 统一在 `/api/v1`。响应为 `{ code, message, data }`（`data` 可省略），分页为 `spec.Result[T]`：`{ items, total, page, pageSize, isHasMore, isHasPrev }`。

架构机制以 [`docs/system_design.md`](docs/system_design.md) 为准，开发规范以 [`aiDoc/AIDOC.md`](aiDoc/AIDOC.md) 为准。

## 架构

依赖单向。Controller 只做绑定、校验、DTO 映射和响应，只依赖 usecase 主包的接口与 `NewXxx`。业务编排在 usecase；数据访问契约在 repo 主包。`domain` 提供 `entity`、`spec`、`ecode`。`internal/app` 是唯一的装配与生命周期入口。

三种执行方式共用同一套 Repo、Domain 和 Pkg：

- 请求驱动：`controller → usecase → service / repo`
- 事件驱动：`Publisher → eventbus → pkg/mq → handles`（Handles 不发布事件）
- 时间驱动：`app` 注册任务，`usecase/scheduler` 按已注册定义调度

`restapi/v1` 按访问级别分 `public`、`authenticated`、`authorized`、`sensitive`。CRM、事件与任务接口只接受新版 IAM 应用会话。管理端和 Flutter Web 走同源 HTTPS 单点登录，[Flutter 原生端](frontend/flutter_application/README.md) 使用系统浏览器和独立公开客户端。请先按[应用登记说明](docs/controller/crm.md)配置应用、服务、客户端及用户资格。旧版三项配置不能继续使用。

## 当前切片

| 切片 | 入口 | 说明 |
| --- | --- | --- |
| 身份与协作 | `/api/v1/crm` | 主责、待分配池、接收与历史 |
| 导入与治理 | `/api/v1/crm/imports` | 预览、提交、对账、复核与回退 |
| 资源目录 | `/api/v1/crm/businesses` 等 | 主体、场所、人员、联系方式与任职 |
| Catalog 示例 | `public/catalog.go` | 读取已发布目录条目，演示完整分层 |
| 事件管理 | `authorized/events.go` | 事件中心健康与统计 |
| 任务 / 调度 | `authorized/tasks.go` | 任务管理与调度注册 |

`grpc` 目前只有占位。

## 技术栈

- Go 1.27、Gin、Uber Fx、GORM
- 数据库：只支持 PostgreSQL
- 缓存：进程内内存或 Redis（`cache.enabled=memory|redis`）
- 事件传输：进程内内存队列或 RabbitMQ（`mq.url=memory` 或 `amqp://...`）
- 配置：`config/data/config.env`，`KEY=VALUE`
- 管理端：`frontend/web`（Ant Design Pro）

## 本地运行

```bash
cp -n config/data/config.env.example config/data/config.env
# 按本机 PostgreSQL 修改 DATABASE_DSN

go run ./cmd/app ./config/data
```

默认监听 `:8080`。示例接口：`GET /api/v1/catalog-entry?id=entry-1`。

管理端：

```bash
cd frontend/web
npm install
npm run dev
```

后端测试：

```bash
./scripts/test-backend.sh
```

不要在仓库根执行 `go test ./...`，该通配会扫进 `frontend/`。

开发顺序见 [分阶段开发计划](docs%202/14-分阶段开发计划.md)。新增业务切片遵循 [开发工作流](aiDoc/relations/development-workflow.md)。
