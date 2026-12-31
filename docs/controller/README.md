# Controller 层文档索引

描述 `internal/controller`（`restapi/`、`grpc/`）的路由组织、请求/响应契约与控制层边界。

## 文档清单

- [阶段 5 来源、原文归并、影响复核与通知](phase5.md)
- [阶段 6 AI 助手与人工确认](phase6.md)
- [跨模块授权与路由验收](../app/backend-audit.md)
- [M16 通信中心与 M17 规则自动化](phase7.md)
- [阶段 4 商务运营、指标与市场快照](phase4.md)
- [阶段 3 线索、商机、跟进、客户与站内提醒](phase3.md)
- [阶段 2 品牌、关系核实与路径查询](phase2.md)
- [阶段 1 路由、字段授权、CSV 示例与联调](phase1.md)
- [`checklist.md`](./checklist.md)：Controller 评审清单

## 当前代码中的接口

| 分组 | 文件 | 说明 |
| --- | --- | --- |
| `authorized` | `restapi/v1/sales.go` | 销售与工作台路由，操作权限与当前读取范围取交集 |
| `authorized` | `restapi/v1/relation.go` | 品牌、关系、证据、核实和路径 |
| `authorized` | `restapi/v1/resources.go` | 名单、主体场所、人员任职与独立联系方式授权 |
| `public` | `restapi/v1/public/sso.go` | 应用登录回调、轮换与退出 |
| `public` | `restapi/v1/public/catalog.go` | 读取已发布目录条目 |
| `authorized` | `restapi/v1/authorized/events.go` | 事件健康/统计 |
| `authorized` | `restapi/v1/authorized/tasks.go` | 任务/调度管理 |
| `authenticated` | `authenticated/me.go` | IAM 当前用户 |
| `authorized` | `authorized/responsibility.go` | 主责列表、审计与接收 |
| `sensitive` | `sensitive/responsibility.go` | 主责登记、释放和转交 |
| `grpc` | 仅 `doc.go` 占位 | 尚无业务服务 |

HTTP 请求和响应 DTO 分别放在 `restapi/v1/request`、`restapi/v1/response`。各协议独立实现处理方法、参数绑定、DTO 和输出。即使调用同一个用例，`restapi` 与 `grpc` 也禁止相互引用。不要通过 `controller/common` 转发，业务复用放在用例层。

`restapi/router.go` 只组织协议分组。语言由 `restapi/middleware.Locale` 按 `lang` 或 `Accept-Language` 写入请求。

## 当前路由

| 接口 | 分组 | 说明 |
| --- | --- | --- |
| `GET /api/v1/catalog-entry` | `public` | 按 `id` 读取已发布目录条目 |
| `GET /api/v1/events/health` | `authorized` | 事件中心健康 |
| `GET /api/v1/events/stats` | `authorized` | 本实例实时概览 |
| `GET /api/v1/tasks` | `authorized` | 分页查询任务 |
| `GET /api/v1/tasks/methods` | `authorized` | 列出已注册任务方法 |
| `GET /api/v1/tasks/{id}` | `authorized` | 任务详情 |
| `POST /api/v1/tasks` | `authorized` | 创建任务 |
| `PUT /api/v1/tasks/{id}` | `authorized` | 更新任务 |
| `DELETE /api/v1/tasks/{id}` | `authorized` | 删除任务 |
| `POST /api/v1/tasks/{id}/trigger` | `authorized` | 手动执行任务 |
| `PUT /api/v1/tasks/{id}/enabled` | `authorized` | 设置任务启用状态 |

[CRM 路由及 IAM 授权表](crm.md) 也包括事件和任务的权限要求。

任务查询兼容旧参数 `current`，优先使用 `page`。只传 `current` 时响应带 `Deprecation: true`。`pageSize` 最大 100。

`GET /api/v1/events/stats` 是当前实例的实时概览。计数按进程累计，进程重启后重新计数。最近 50 条活动从本实例事件日志倒序读取。`pending` 为订阅队列待投递总数，未订阅或任意队列不可读时为 `null`。

任务列表及详情回传 `group`、`policy`、`retry`、`timeoutSec`。并发策略 `allow` 允许并行，`forbid` 串行等待，`skip` 跳过重叠。重试 0 至 10 次，单次超时 1 至 86400 秒。`executorType=method` 使用 `{"method_name":"events.health","params":{}}`。选用 `http` 可配置 `{"url":"https://example.org/hook","method":"POST"}`。

## 使用规范

- 新增接口前先在本目录补切片说明，并同步路由与 swag 注释
- 当前 Swagger 文档在 [`docs/swagger/`](../swagger/)，浏览页是 `index.html`。改注释后运行 `make swagger`。`DOCS_ENABLED=true` 时，运行中的服务在 `/swagger/index.html` 提供同一份文档
- 控制层不做业务编排、不直连 repo
- 响应统一使用 `response/*` DTO，不暴露 entity/spec
- 错误返回走 `Fail` / `HandleError`
