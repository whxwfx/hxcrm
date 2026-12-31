# M01–M18 后端核查与验收矩阵

2026-12-30 · Go 1.27.5 · PostgreSQL 18.6 · 仅后端

按需求目录 `docs 2/` 第 06、07、08、13、17、18 章及模块卡核对。18 个模块的 54 项任务均有本地后端实现或外部服务接入契约，S01–S10 均有数据库回归。M01 的应用登记仍须在实际 IAM 环境执行。模块卡中单列的后续扩展和前端未纳入本次验收。

## 本次补齐

- **停用交接**。主管释放主责时，在授权组织内同步回收未结线索、撤销协作、暂停处理中的名单批次及停用人员执行的活动规则、取消尚可外发的通信。结果未知的会话保留对账。恢复登录不会自动续发。单独登记主责支持合作对象，count 仍只统计释放的主责。
- **名单与凭证**。关联导入行要有该组织的导入读取权。effective 按合同编号、签署、生效区间、主体、业务和可见范围核验，写事务内锁定合同并记录核验版本。仅已签未生效、业务错配、主体错配均被拒绝。该规则应用于新增或重新核验，未批量改写历史凭证。
- **任职期限**。联系行动和提醒检查计划联系日，任职结束日不可用。已不适用的行动允许取消。预约外呼和行动按同一 UTC 日期边界处理。
- **助手关系工具**。遍历前过滤每条关系和两端节点，应用助手及工具授权。越权路径不参与选路或形成模型依据。
- **验收补测**。补足来源、批次、场所、人员、产品、报价、合同、合作、指标绑定、情报来源、订阅、通信列表及摘要详情。验证分页、权限、跨阶段追溯、重复操作及历史身份。

## 任务与证据

首列链接对应接口说明。中间列依次对应 F01、F02、F03。测试名均可在 [internal/app](../../internal/app/) 定位，IAM 协议测试位于 [webapi](../../internal/repo/webapi/)。

| 模块 | 任务与后端落点 | 场景及代表测试 |
| --- | --- | --- |
| [M01 身份与协作](../controller/crm.md) | 服务身份及权限登记契约、主责与部门、释放转交签收和审计 | S09 · TestIAMProtocol、TestCRMHandOverPostgres、TestCRMCrossOrgPostgres、TestAuditContractS09Postgres、TestAuditInactiveS09Postgres |
| [M02 名单导入](../controller/phase1.md) | 来源映射、匹配复核、异步提交与受保护回退 | S01 · TestImportS01TwentyThousandPostgres、TestImportReviewRollbackPostgres、TestImportCSVAndConcurrentWorkersPostgres |
| [M03 主体与场所](../controller/phase1.md) | 主体资质、场所经营期间、曾用名及历史关联 | S01、S10 · TestDirectoryS10Postgres、TestCommerceS03S04S10Postgres |
| [M04 人员与任职](../controller/phase1.md) | 联系偏好、并行任职与结束、决策角色和时点查询 | S02、S07 · TestDirectoryPersonPostgres、TestAuditAffiliationWindowPostgres |
| [M05 品牌与关系](../controller/phase2.md) | 持有与加盟、股权及控制证据分别核实、时点和可见路径 | S02、S07 · TestRelationBrandsPostgres、TestRelationS02Postgres、TestRelationS07Postgres |
| [M06 业务与线索](../controller/phase3.md) | 目录来源、分配认领评估、幂等转化及回收 | S03、S04 · TestSalesS03ConversionPostgres、TestSalesLeadAllocationsPostgres |
| [M07 商机](../controller/phase3.md) | 需求决策链、演示谈判预测、核实赢单与失单重启 | S04、S05 · TestSalesS04OpportunitiesPostgres、TestIntelS05Postgres |
| [M08 跟进](../controller/phase3.md) | 多项目关联、异议承诺附件、行动及提醒 | S03、S06 · TestSalesMeetingAndActionsPostgres、TestPilotS06Postgres |
| [M09 客户](../controller/phase3.md) | 历史及生效凭证、分级归属协作、交接与分业务结束 | S09、S10 · TestSalesCustomerS09S10Postgres、TestCommerceS03S04S10Postgres |
| [M10 报价与合同](../controller/phase4.md) | 产品及报价版本、独立审批及多方签署、履约和补充续约 | S03、S10 · TestCommerceExpiryPostgres、TestCommerceS03S04S10Postgres、TestAuditContractS09Postgres |
| [M11 合作](../controller/phase4.md) | 覆盖范围、分店安装培训上线、投诉续费和终止 | S03、S04 · TestCommerceS03S04S10Postgres、TestCommerceExceptionAndFunnelPostgres |
| [M12 经营指标](../controller/phase4.md) | 外部标识绑定、分期幂等同步、隔离对账及迟到修订 | S08 · TestCommerceConcurrentSyncPostgres、TestCommerceS08Postgres |
| [M13 情报](../controller/phase5.md) | 来源和区域行业订阅、转载归并与原文版本、影响匹配和人工发布 | S05 · TestIntelS05Postgres、TestIntelVersionsPostgres、TestIntelStaleAndHandoverPostgres |
| [M14 工作台](../controller/phase3.md) | 日程汇集、频率免打扰、提醒去重及回执再鉴权 | S03、S09 · TestSalesWorkbenchPostgres、TestSalesRefusalAndRevocationPostgres |
| [M15 助手](../controller/phase6.md) | 授权上下文、带依据的建议、人工确认后建行动 | S05、S07 · TestAssistantS05Postgres、TestAssistantRejectExpiryPostgres、TestAuditAssistantGraphBoundsPostgres |
| [M16 通信](../controller/phase7.md) | 来电和预约外呼、许可录音与转写、摘要审批和回复 | S06 · TestPilotS06Postgres、TestPilotDeliveryPostgres、TestPilotRevocationPostgres |
| [M17 自动化](../controller/phase7.md) | 事件窗口、模拟审批、执行防重与暂停补偿 | S05、S08 · TestPilotS05Postgres、TestPilotS08Postgres、TestPilotPausePostgres |
| [M18 统计与地图](../controller/phase4.md) | 样本去重及口径、覆盖漏斗和流失、快照下钻与导出 | S04、S08 · TestCommerceS08Postgres、TestCommerceExceptionAndFunnelPostgres |

## 联合验证

- [S03、S04、S10](../../internal/app/commerce_test.go) 在同一组数据上从导入、认领、评估、转化、拜访和演示谈判走到签署、赢单、合同生效及客户核验。十店签约、六店上线，长护险暂停和软件在谈独立存在。更名、转让、注销后仍能用合同引用逐级回查报价、商机、活动、线索及名单原始行。每次读取都走相应接口权限。
- [S09](../../internal/app/backend_flow_test.go) 以已签未生效的合同和实际商机演练。甲被停用，主管释放并核对未接收清单。乙在签收之前无个人合同访问权，签收后可激活并记录未履约事项。甲恢复后无权代替乙继续履约，历史作者保留。组织读取权限与主责操作权独立判定。
- [权限与队列](../../internal/app/backend_audit_test.go) 复测跨组织释放、重复释放、批次续跑、沟通取消、规则暂停、联系日边界以及列表过滤。[路由测试](../../internal/app/backend_routes_test.go) 对比 157 个 CRM 方法与路径、Bearer 及响应声明。每个接口覆盖未登录、停用、受限和 IAM 降级四种请求及禁用缓存。

## 执行结果与复现

本机一次性 PostgreSQL 容器，使用合成数据、独立 schema 和模拟 IAM。两轮后端测试各 34 个有测试的包通过。带库的 App 与 service 专项覆盖测量中，56 组顶层 PostgreSQL 测试通过。对 service、persistent/store、v1/authorized 三个包合并统计的语句覆盖率从 76.8% 提至 79.3%。

| 检查 | 结果 |
| --- | --- |
| S01 两万行首导 | 新增 19,997、跳过 1、复核 1、失败 1，更新和待处理为 0 |
| 重导同一名单 | 新增和更新均为 0，跳过 19,997、复核 2、失败 1，手改字段保留 |
| 列表和关系试点 | 2 万主体、10 并发各 100 请求。10 万任职列表样本 P95 65.0 ms，10 万关系三层路径 P95 84.9 ms。上限 100 节点、300 边，预设高扇出样本触发 50/100 次截断 |
| 工程 | Go 列包、依赖检查、vet、编译、Swagger 生成、Fx 装配、全量竞态检测通过 |
| 迁移及服务 | 000001–000013 顺序执行后重跑无新增。000013 空表回退在事务内演练，有数据时正确拒绝回退。启动后 healthz、readyz、Swagger 均 200。未配 IAM 时 157 个接口无令牌均 401、携带测试令牌均 503 |

在仓库根目录执行以下命令。带库步骤使用单独的测试库，通过环境注入 IAM_TEST_DSN。常规测试不执行依赖数据库的用例。

```sh
make swagger
make test-backend
make test-backend-db
go test -mod=readonly -count=1 -v -coverpkg=./internal/usecase/service,./internal/repo/persistent/store,./internal/controller/restapi/v1/authorized -coverprofile=/tmp/hxcrm-backend.out ./internal/app ./internal/usecase/service
go tool cover -func=/tmp/hxcrm-backend.out
make check-doc-paths
```

## 仍需真实环境验收

- IAM 应用登记、角色范围、会话撤销时效、强认证、转岗与组织隶属核验。当前主管发起释放，未接收实时停用推送。跨服务状态变化需重新盘点。
- 真实名单及指标源授权和对账、情报来源许可、HXGoAI 模型和费用、通信渠道的许可、回执、转写及计费。协议测试使用本地替身，未向真实客户发信或拨号。赢单签署凭证、历史及例外证明由授权人员核实。
- 部署环境压测、留存审批、附件安全检测、数据库与附件联合恢复及监控告警演练。上述本机时延不含真实 IAM 和公网链路。
