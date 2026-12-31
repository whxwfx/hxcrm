# 阶段 5 后端测试记录

2026-12-30 · Go 1.27.5 · PostgreSQL 18.6 · [M13 接口与权限](../controller/phase5.md)

用本机一次性 PostgreSQL、独立 schema、模拟 IAM 和合成政策数据验证。从 Gin 路由进入真实控制器、用例与持久化层。未向外部渠道推送或抓取文件。

## 验收场景

| 测试 | 结果 |
| --- | --- |
| TestIntelS05Postgres | 三次转载先到，同文号官方原文后到，共一个事件、四份文章。第二份正式修订到达后保留两版。按业务、辖区和暂停原因筛选，仅一条符合。复核前无通知，主责人重复订阅仍只收到一次，订阅者看不到未授权商机。已读可重试，退订后仍接收原版撤回通知 |
| TestIntelVersionsPostgres | 征求意见稿与正式稿共用文号，不改变现行版。旧版补发被拒绝，驳回留痕。未来生效版本不能提前取代当前版，已生效文件撤回后不自动恢复旧版 |
| TestIntelSourceAndReplayPostgres | 非授权域名、第三方冒充原文、冒用外部标识、同版内容冲突、来源过期和停用均被拒绝。事务回滚不残留事件 |
| TestIntelStaleAndHandoverPostgres | 复核时拒绝越权目标、重复勾选、主体已更新及商机已恢复的旧候选。失败不留通知。交接后旧负责人无法读取影响明细，撤回时通知原接收人和新负责人 |
| TestIntelConcurrentPostgres | 四路并发录入只生成一个版本。并发发布与撤回各仅一次成功，收件箱各有一条对应通知 |
| 用例单测 | 覆盖生效时刻、提前撤回、关键词归一化、主责版本变化和订阅接收人合并 |

## 工程检查

常规后端测试和 PostgreSQL 全量竞态检测各有 34 个测试包通过。5 组数据库用例与 3 组业务单测开启竞态检测连续执行 3 次，24 次通过。Go list、用例依赖方向、Go vet、编译和 Fx 装配通过。Swagger 生成后核对 15 个操作的路由、方法、Bearer、路径参数、请求体及定义引用。

独立迁移程序从空库执行至 000011，重放无待升级版本。在临时事务验证 000011 空表回滚成功。写入合成来源后，回滚脚本按预期拒绝删除数据。实际启动服务，健康、就绪及 Swagger 返回 200。来源、订阅、事件、情报通知入口未带令牌均返回 401，使用模拟令牌且未配置 IAM 时均返回 503。服务正常退出。

## 复现

需要数据库的命令请将 `IAM_TEST_DSN` 指向可创建 schema 的一次性测试库。常规脚本会跳过数据库测试。

```sh
./scripts/test-backend.sh
./scripts/test-backend.sh --with-db --race
go test -mod=readonly -count=3 -race -run '^TestIntel' -v ./internal/app ./internal/usecase/service
go vet ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...
make swagger
make check-doc-paths
```

试点仍需验证正式 IAM 授权矩阵、实际来源许可、发文机关及文号规范，并用真实地址和暂停原因评估候选漏匹配率。自动采集、外部消息渠道和 AI 解读不在本次测试范围内。
