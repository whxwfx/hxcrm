# UseCase 文档索引

描述 `internal/usecase` 的契约、编排边界与实现落位。

线索与客户写入用例按凭证类型获取源资源权限。关系工具将调用范围传入图查询和事实复查。见[跨模块验收](../app/backend-audit.md)。

## 文档清单

- [`events.md`](./events.md)：事件中心管理用例（健康/统计）
- [`checklist.md`](./checklist.md)：UseCase 评审清单

## 当前代码切片

| 契约（主包） | 实现 | 说明 |
| --- | --- | --- |
| `intelligence.go` | `service/intelligence.go`、`intelligence_access.go`、`intelligence_lookup.go`、`intelligence_review.go` | 授权范围、版本生效、订阅命中和人工复核。见[阶段 5](../controller/phase5.md) |
| `assistant.go` | `service/assistant.go`、`assistant_access.go`、`advice.go` | 最小上下文、工具授权、引用与决策校验。见[阶段 6](../controller/phase6.md) |
| `pilot.go` | `service/communications.go`、`delivery.go`、`call_records.go`、`automation.go`、`rule_execution.go`、`pilot_worker.go` | 授权通信、复核、规则模拟和单步补偿。见[通信与规则](../controller/phase7.md) |
| `commerce.go` | `service/commerce_access.go`、`quotes.go`、`contracts.go`、`cooperations.go`、`metrics.go`、`market.go` | 合同审批、实施状态、指标修订与统计口径。见[阶段 4](../controller/phase4.md) |
| `sales.go` | `service/sales_access.go`、`leads.go`、`opportunities.go`、`customers.go`、`activities.go`、`workbench.go` | 销售阶段、人工核实、履约、日程与提醒。见[阶段 3](../controller/phase3.md) |
| `relation.go` | `service/relation.go`、`service/graph.go` | 证据、人工核实、共同股东及有界路径查询。见[阶段 2](../controller/phase2.md) |
| `directory.go`、`person.go` | `service/directory.go`、`service/person.go` | 分开查询和维护，校验历史期间、证据、拒联和使用范围 |
| `imports.go` | `service/imports.go`、`service/import_worker.go` | 授权映射、预览匹配、分段提交、独立复核和回退。见 [阶段 1](../controller/phase1.md) |
| `SSO`、`CurrentProfile` | `service/sso.go` | 应用登录、刷新、退出、当前用户与运维权限 |
| `Access` | `service/access.go` | 实时校验 IAM 会话、策略与范围 |
| `ResponsibilityLookup`、`ResponsibilityManagement`、`Receipt` | `service/responsibility.go` | 主责查询、分配与本人回执，详见 [交接规则](../controller/crm.md) |
| `CatalogUseCase` | `service/catalog.go` | 读取已发布目录条目，成功后发布 `catalog.read` |
| `EventUseCase` | `events/management.go` | 只查询健康和统计。`NewEvent` 直接返回实现，无 `service` 包装 |
| `TaskUseCase` | `scheduler/` | HTTP 管理与启动加载分开，App 共享一个调度实例 |

支撑包：`events/`（含 `eventbus`、`handles`、`payloads`）、`service/`、`scheduler/`。无 Modules 层，无 `usecase/core`。当前仓库没有 `support/` 子包。

## 使用规范

- UseCase 接口与 `NewXxx` 放在主包；controller 只依赖主包
- 实现子包不得反向依赖 usecase 主包
- UseCase 不依赖 `gin.Context`，统一 `context.Context`
- 跨层 IO 使用 `domain/spec`（`Input` / `Query` / `Filter` / `View`）
- 事件发布在业务动作完成后执行；Handles 不发布事件
- 文档与代码同步变更
