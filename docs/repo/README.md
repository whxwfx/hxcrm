# Repo 领域文档索引

描述 `internal/repo` 的接口分层、实现模式与当前仓储边界。

## 文档清单

- [`checklist.md`](./checklist.md)：Repo 评审清单

## 当前代码切片

| 契约（主包） | 实现落位 | 说明 |
| --- | --- | --- |
| `intelligence.go` | `persistent/store/intelligence.go`、`intelligence_events.go`、`intelligence_review.go` | 授权来源、事件归并锁、按范围匹配商机、原子复核及站内通知去重 |
| `assistant.go` | `persistent/store/assistant.go`、`assistant_facts.go`、`assistant_evidence.go`、`webapi/hxgoai.go` | 受限查询、证据复查、建议及任务事务、推理用量 |
| `pilot.go` | `persistent/store/pilot*.go`、`webapi/channel.go` | 渠道和许可、录音独立存储、版本化规则与动作防重、回执对账 |
| `commerce.go` | `persistent/store/commerce_access.go` 及报价、合同、合作、指标、市场仓储 | 合同及项目主责、经营期间锁、来源去重、历史版本、可重复读与快照批量写入 |
| `sales.go` | `persistent/store/sales_access.go` 和线索、商机、客户、活动、任务、收件箱仓储 | 复用主责、锁定主体、阻止重复机会、按权限过滤关联并按周期去重 |
| `relation.go` | `persistent/store/relation.go`、`graph.go` | 端点外键、期间互斥、历史回放与按可见邻接关系批量取证。注销与回退共用主体锁 |
| `directory.go`、`person.go` | `persistent/store/directory.go`、`persistent/store/person.go` | 双端数据范围、期间互斥、版本及偏好历史 |
| `imports.go` | `persistent/store/imports.go`、`import_queue.go`、`import_rollback.go` | 原始行、分段事务、版本保护和回退引用检查 |
| `iam.go` | `webapi/iam.go` | IAM 应用票据、令牌轮换、退出、实时会话、策略、用户与成员资格，不缓存授权 |
| `responsibility.go` | `persistent/store/responsibility.go` | 范围过滤、版本条件更新及同事务审计 |
| `catalog.go` → `CatalogReader` | `persistent/store/catalog.go` | 按标识读取已发布目录条目。不存在或未发布时返回 `(nil, nil)` |
| `scheduled_task.go` → `ScheduledTaskRepo` | `persistent/store/scheduled_task.go` | 调度任务持久化。`CreateIfAbsent` 只补缺失行 |

GORM 实现平铺在 `persistent/store`。当前仓库没有 `persistent/memory`、`persistent/reader`、`persistent/writer`、`persistent/tx`、`persistent/cached`或 `state/`。

## 事务与缓存

Store 使用 GORM 执行常规读写。需要原子完成的多实体操作归属最合适的主要实体 Repo。CRM 主责使用 PostgreSQL UPDATE RETURNING 获取实际变更行，并批量写入对应版本快照。任一审计插入失败会回滚整次写入。

当前仓库没有落地缓存键包，也不保留空的 `cachekey` 目录。业务写入不经过结果缓存。

## PostgreSQL 边界

持久化依赖 PostgreSQL。迁移 SQL 在仓库根目录 `migrations/`，执行器在 `internal/app/migrates`。

## 使用规范

- 新增仓储接口前先补文档：职责、读写路径、缓存策略
- 实现注明落在 `persistent/store`，确有需要时再拆 reader / writer / tx / cached
- 接口及方法按数据操作命名
- 文档与实现同步变更

主责释放通过 `store/inactive.go` 处理同组织的关联工作，通信清理共用版本及审计逻辑。客户凭证查询在写事务内锁定有效合同。见[跨模块验收](../app/backend-audit.md)。

## 关联文档

- 系统总设：`docs/system_design.md`
- Repo 专项规范：`docs/architecture/03-repo-spec.md`
