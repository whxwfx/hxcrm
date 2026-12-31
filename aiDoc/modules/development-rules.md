# 通用开发规范与 AI 约束（AIDOC §19 / §20 / §21）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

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

已确认的架构约束包括：整体目录；V1 按公开、认证、权限、敏感操作四类实现分包，各实现按需分别注入 Usecase 主包接口；App/Fx 装配；三层调用体系；Domain 三子包；Entity 与 GORM 模型统一且无 JSON 标签；Spec 无 GORM 标签；Entity/Spec 不直接对外返回；Repo 按数据操作定义小接口，默认单 Store 使用 GORM；Repo 内部事务及按需缓存；Usecase 主包对外且内部不反向依赖；协议隔离；Service、Support、Events、Scheduler 平级；Support 三种依赖方式与按需对外封装；Support 动态运行时；Controller 经 Usecase 发布事件；Service 发布业务事件；Support 和 Handles 禁止发布事件；Handles 组合处理单元完成消费；底层 MQ 负责 ACK、重试、死信；Scheduler 提供调度及任务注册；Pkg 独立；禁止循环依赖。

以下为待定实现策略，不作为已经选定的技术方案：缓存 TTL、失效失败补偿、并发回填保护、数据库与 MQ 一致性及 Outbox 选型、事件重试具体策略、动态运行时状态及失败回滚、多实例配置同步、分布式任务协调、Scheduler 独立事件发布权限、具体接口签名及实现文件组织。
