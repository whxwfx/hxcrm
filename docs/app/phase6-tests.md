# 阶段 6 后端测试记录

2026-12-30 · Go 1.27.5 · PostgreSQL 18.6 · [M15 契约](../controller/phase6.md)

在一次性 PostgreSQL 容器、测试独立 schema 上，通过 Gin、Fx、用例和实际仓储验证。使用模拟 IAM、合成业务资料和本机 TLS 推理服务。未调用生产接口。

## 验收结果

| 测试 | 验证结果 |
| --- | --- |
| TestAssistantS05Postgres | 待审政策不能生成建议。人工发布后按已确认目标同时引用现行版与暂停原因。另一业务员不可见。撤销政策后禁止确认，商机仍暂停 |
| TestAssistantS07Postgres | 只有受限股东时找不到路径。补入协会路径后返回两条有出处的边，受限股东姓名与 ID 均未出现 |
| TestAssistantApprovalPostgres | 越区查询不返回名称及总数，不发起推理。工具未授权被拒绝。用户停用后无法确认。四路并发确认仅一次成功，产生一条行动。标记失效仍可定位任务，移出有效采纳数 |
| TestAssistantRejectExpiryPostgres | 驳回前后商机详情一致。推进商机后旧建议过期。转派后旧负责人不能读取或采纳，新负责人不能查看他人的建议 |
| TestAssistantManualPostgres | 未配置模型可手填，主体编号、越界或重复引用不能提交。时间冲突可改期重试，保留手填标志及原始失败原因 |
| TestAssistantDuringInferencePostgres | 推理期间修改商机，保存旧结果返回 409。超时转手填，记录一次调用 |
| TestAssistantActivityVisitPostgres | 无可见跟进时提示核实，新增跟进后使用其时点。沟通建议可查摘要和异议，确认后任务关联原跟进 |
| TestAssistantMarketContractPostgres | 分母未知时明确标注，个人范围不能取得组织统计。草拟合同不可引用，签署后可核对版本及条款 |
| TestAssistantRecommendations | 七个工具的合法动作、跨工具动作、缺失和伪造引用 |
| TestAssistantHXGoAI | TLS 端点、服务凭据、单次调用、计量、超时、重定向、超长响应、模型不匹配、额外指令、缺用量与预算 |
| TestAssistantConfig | 完整配置可加载，无效地址、令牌、模型、时长、单价和限额均被拒绝 |

## 工程检查

常规后端测试、带数据库的全量竞态检测各通过 34 个有测试的包。以上 11 组专项测试开启竞态检测连续执行 3 轮，33 次均通过。Go list、依赖方向、Go vet、编译与 Fx 装配通过。重新生成 Swagger 并核对 6 个操作的路由、方法、Bearer、路径参数、请求体和定义引用。

从空库迁移到 000012，重复执行无待升级版本。空表可在事务中回滚，存在合成建议时回滚脚本拒绝删表。独立服务的健康、就绪及 Swagger 返回 200。全部 6 个助手接口未携带令牌时返回 401，模拟 Bearer 且未配置 IAM 时返回 503。服务收到终止信号后正常退出。

## 复现

数据库测试使用 `IAM_TEST_DSN` 指向允许创建 schema 的专用测试库。常规脚本跳过数据库测试。

```sh
./scripts/test-backend.sh
./scripts/test-backend.sh --with-db --race
go test -mod=readonly -race -count=3 -v -run '^TestAssistant' ./internal/app ./internal/usecase/service ./internal/repo/webapi ./config
go vet ./cmd/... ./config/... ./internal/... ./pkg/... ./test/... ./migrations/...
make swagger
make check-doc-paths
```

部署前需用实际 IAM 授权矩阵、HXGoAI 服务密钥和模型别名联调，核对服务端限额、返回用量与实际账单。当前验证范围是单目标同步建议和人工行动，未启用外发、语音或异步代理回调。
