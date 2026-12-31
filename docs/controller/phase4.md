# HXCRM 阶段 4 · 合同、实施与经营分析

[测试记录](../app/phase4-tests.md) · [IAM 与主责](crm.md) · [销售与客户](phase3.md) · [Swagger](../swagger/swagger.json)

所有路径都以 `/api/v1/crm` 开头，使用 Bearer 令牌。请求体只接受已声明的 JSON 字段。创建资源通常返回 `data.id`，写入指标返回事件，执行对账返回统计。分页用 page、pageSize，默认 20 条，上限 100 条。时间戳使用 RFC 3339，月份使用 UTC 的 YYYY-MM。

## 接入与数据范围

按 [IAM 接入说明](crm.md) 登记下列对象。每个写入和导出动作与该对象的 read 权限取交集。服务按[策略代码](../../internal/usecase/service/commerce_access.go)请求字段授权。缺少必需字段权限时拒绝访问。

| 对象 | 动作 | 数据约束 |
| --- | --- | --- |
| crm.commerce | read、configure、draft、approve、sign、operate、team | 目录和销售读取权。产品配置限组织范围，报价按创建人或组织，合同和合作按 M01 主责或协作范围 |
| crm.metrics | read、configure、sync、reconcile | 来源与目录同组织，要求 org、org_tree 或 all |
| crm.market | read、define、export | 市场、目录、销售、关系、商务的组织级读取范围取交集。包含指标时再校验指标范围。导出单独授权 |

每次读快照或导出都重新鉴权。个人范围不开放组织报表。合同和合作记录各自的 responsibilityID，转交时旧协作权清除，接收后才能续办。业务版本 version 与主责版本 assignmentVersion 独立。

## M10 报价与合同

| 路径 | 操作 |
| --- | --- |
| GET、POST /products | 查或建业务产品。提交 orgID、lineID、name、unit、currency 和 priceCents |
| GET、POST /quotes | 查或建报价。提交 businessID、lineID、validUntil、note 和 items，可关联 opportunityID 与 previousID |
| GET /quotes/{id} | 按报价 ID 复原产品名、单位、数量、单价和总价 |
| GET、POST /contracts | 查或起草合同。提交 quoteID、number、kind、terms、startAt、endAt、parties，可带 locationIDs、previousID、outstanding |
| GET /contracts/{id} | 查合同、报价、各方、场所、主责和历史 |
| POST /contracts/{id}/actions | 主责人提交 version、action、note，可更新 outstanding。动作有 submit、activate、fulfill、expire、terminate、complete |
| POST /contracts/{id}/reviews | 审批人提交 version、decision 和 note。approve 或 reject，禁止起草人自审 |
| POST /contracts/{id}/signatures | 提交 version 以及每一方的 businessID 和 evidence，须一次覆盖全部签约方 |

金额采用整数分，币种为三位大写字母。报价每项传 productID、quantity、unitCents，单价可与目录价不同。同一报价限 100 项，禁止混用币种、重复产品和溢出。传 previousID 时沿同主体、业务与商机递增版本，每版只有一个后继。通过商机和线索可追到导入批次及行号。

合同至少列出两方，逐方填写 businessID 与 role，必须包含报价主体。主合同 original 无前件。驳回或报价过期后，使用 revision 新起草并重新审批。已签合同可用 amendment 或 renewal 新建补充协议或续约，均用 previousID 关联原合同，使用新编号。

提交、通过和签署均检查报价及合同截止时间。签名前复核主体和场所经营期间。签后价格、条款、签约方名称与登记代码、场所和经营期间固定，签署凭据仅作人工登记。生效区间含起始、不含终止。履约、到期、提前终止和完成单独留痕，未履约事项由 outstanding 保存。

## M11 合作与运营

先由主管按 [M09](phase3.md) 核实客户业务，再用 POST /cooperations 提交 customerID、lineID、scope、locationIDs、contractID 和可选 outstanding。合同应在有效期内且已生效，场所及当前经营期间必须在合同中。仅已核准 exception 的业务可省略合同，保留批准依据。同一主体的同一业务只能存在一份未终止合作，登记范围最多 50 个场所。

GET /cooperations 可按 businessID、lineID、state 过滤。GET /cooperations/{id} 返回安装、培训、上线时间、累计上线数 live、成员和历史。POST /cooperations/{id}/members 由主责人提交 assignmentVersion、userID 和可选 remove。

POST /cooperations/{id}/actions 要求当前主责人或成员提交 version、action、note。按场所执行 install → train → live 时必填 locationID，复查有效合同或例外、客户业务及经营期间。暂停 pause 保留义务，resume 根据既有进度恢复。complaint、renew 分别登记投诉和续费。terminate 留存未履约事项和全部历史，禁止后续推进。M09 结束某个客户业务前需先终止该业务的合作，其他业务独立处理。

## M12 经营指标

1. GET、POST /metric-sources 管理授权口径。提交 orgID、lineID、system、metric、unit、permission、expiresAt。permission 只填授权凭据引用。lastSyncAt 标识最近一次新事件到达时间。
2. GET、POST /metric-sources/{id}/bindings 查询和确认映射。externalID、businessID 和 evidence 必填。每个来源内一对一，禁止按名称匹配。
3. POST /metric-sources/{id}/events 只接收期间汇总。必须给出 eventID、externalID、period、revision、value、complete 和 occurredAt。value 为非负整数，complete 必须显式指定。拒绝未知字段。授权到期后停止绑定、同步、对账和使用该来源创建新快照。
4. GET /metric-sources/{id}/events 可按 period、externalID、state 核对修订。相同来源和事件号的相同内容返回原 ID，变更内容重放返回 409。不同事件占用相同外部标识、月和修订号时记为 conflict。无映射为 unmatched，正常为 accepted。
5. POST /metric-sources/{id}/reconcile 提交 period 和 expected 应报主体数。仅对已补映射的 unmatched 记录恢复绑定。received 是收到的不同事件数，isolated 是剩余隔离量，accepted 含已接受历史版本。每个外部标识只取最高修订，最新版本不完整则缺报。current 和 total 分别为完整主体数及其合计，missing 为应报数与完整数之差的非负部分。原值和修订链均保留。

## M18 统计与市场地图

POST /market-snapshots 提交 orgID、lineID、region、definition、period、denominatorKnown。样本由 targets 中的 businessID 和 brandIDs 对应的有效已核实品牌参与主体取并集。同一主体只计一次。经纬度 latitude、longitude 成对提供，缺失时进入 unlocated。区域与目标由业务方定义，服务不按地址推测坐标。单次最多 1 万个主体、50 个品牌。可用 batchID 限定线索批次，使用指标时同时提交 sourceID 和更早的 baseline 月份。

GET /market-snapshots 按 lineID、period 查快照。GET /market-snapshots/{id} 返回观察时点、全样本 summary 与分页 rows。GET /market-snapshots/{id}/export 输出同一快照的全部明细，UTF-8 CSV 按主体 ID 排序，名称中的公式前缀转义。新修订需重新生成快照，旧结果可复核。

| 指标 | 计算规则 |
| --- | --- |
| 签约与上线 | signedSites 按已签合同中的主体与场所去重，含历史。liveSites 仅计运行中合作已上线且经营期间未结束的场所 |
| 覆盖与流失 | covered 为当前至少有一个有效上线场所的主体数。coverage 为 covered / sample，分母未知返回 null。churned 指存在终止历史且该业务已无未终止合作 |
| 漏斗 | conversion 以期间创建的有效线索为分母，计截至观察时已转化数。winRate 为期间赢单数除以赢单与失单合计，分母为零返回 null。当前推进中与暂停商机单列 |
| 经营变化 | 同来源两个月份分别取最高已接收修订，明细保留事件 ID。缺报或不完整标记 missing，基期零值标记 zero_baseline。仅两期完整且基期非零时判断 declined 或 stable_or_up |

本阶段按业务字典接收汇总并登记人工签署凭据。财务核算、电子签约平台、售后联动、收入回款趋势、自动回访及预测留待后续阶段或扩展。
