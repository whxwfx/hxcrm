# HXCRM 阶段 5 · M13 情报与订阅

[测试记录](../app/phase5-tests.md) · [IAM 接入](crm.md) · [商机与主责](phase3.md) · [Swagger](../swagger/swagger.json)

## 接入约定

路径前缀为 `/api/v1/crm/intelligence`，使用 IAM Bearer 令牌。时间使用 RFC 3339。列表接受 page、pageSize，默认 20 条，每页最多 100 条。请求体使用 JSON，拒绝未声明的字段。录入原文最多 1 MiB，其他有请求体的操作最多 128 KiB。来源停用、退订、已读无需请求体。

IAM 登记 `crm.intelligence`，按[字段策略](../../internal/usecase/service/intelligence_access.go)授予必要权限。情报对象要求 org、org_tree 或 all。各动作与 read 的授权范围取交集。影响对象额外受 `crm.directory/read` 和 `crm.sales/read` 约束，个人销售范围只能访问本人主责或参与的商机。

| 动作 | 接口 | 用途 |
| --- | --- | --- |
| configure | POST /sources、POST /sources/{id}/disable | 配置和停用来源 |
| subscribe | POST /subscriptions、POST /subscriptions/{id}/cancel | 本人订阅和退订 |
| record | POST /articles | 人工录入原文和转载 |
| publish | GET /editions/{id}/candidates、POST /editions/{id}/decisions | 预览候选，人工发布、驳回或撤回 |
| impact | GET /editions/{id}/impacts | 查询已确认且当前有权查看的影响记录 |
| read | GET /sources、GET /subscriptions、GET /events、GET /events/{id}、GET /events/{id}/articles | 查看授权来源、本人订阅、归并事件、修订和原文 |
| read | GET /notices、POST /notices/{id}/read | 本人情报收件箱及已读回执 |

## F01 来源和订阅

按规划第 17 章建议优先登记湖南省及市州官方渠道，具体来源由市场人员核实。来源填写 orgID、name、host、kind、license，授权限时的来源传 expiresAt。host 填精确域名，license 填公开依据或授权凭证引用。official 可登记原文，reference 仅能提供线索。来源停用或过期后不能继续录入、订阅该来源或发布其待审版本，历史记录保留，已发布版本仍可撤回。

订阅填写 orgID、lineID、region、industry、keywords，可用 sourceID 限定某个官方来源。区域和业务须与发布版本一致。标题或正文中必须出现行业词，且命中至少一个订阅关键词。关键词取 1 至 20 个，去除两端空白、转小写并去重。退订保留历史，原先收到的发布如被撤回，仍会收到更正通知。

## F02 原文归并和版本

录入时填写核实后的发文机关和稳定文号。下面使用合成示例，两个 ID 需替换为实际来源和 M06 业务 ID。

```json
{
  "sourceID": "11111111-1111-4111-8111-111111111111",
  "lineID": "22222222-2222-4222-8222-222222222222",
  "externalID": "notice-001-v1",
  "issuer": "某市管理局",
  "documentNo": "市办 2026-01",
  "link": "https://city.example/notice-001",
  "title": "药店处方流转试点",
  "body": "药店处方流转试点合成样本。",
  "kind": "formal",
  "original": true,
  "revision": 1,
  "region": "永州市",
  "keywords": ["处方流转", "试点"],
  "publishedAt": "2026-01-01T00:00:00+08:00",
  "effectiveAt": "2026-02-01T00:00:00+08:00"
}
```

- link 使用与来源域名一致的 HTTPS 地址。服务只保存提交的原文及链接，不发起外部抓取。原文关键词必须能在标题或正文中核对。
- 按组织、发文机关、文号归为一个 eventID，归并时整理空白并将文号转为大写。不同来源的 externalID 可重复。同一来源的相同 externalID、相同内容重放返回原 articleID，内容冲突返回 409。
- 转载填 original=false，保留原始链接、正文和时间，返回的 editionID 为空。正式稿 formal 与征求意见稿 consultation 分别按 revision 留版。仅官方原文生成待审 editionID。相同事件、稿件类型和修订号下的原文发生冲突时拒绝覆盖。正式原文须填 effectiveAt，征求意见稿禁止填写。
- GET /events 可按 lineID、region、search 筛选，search 匹配标题、发文机关或文号。GET /events/{id}/articles 分页对照各来源，GET /events/{id} 返回全部版本、历次复核与 currentID。
- currentID 由已发布且到达生效时刻的正式版决定。征求意见、未来生效、待审、驳回以及生效前就已撤回的版本均不会取代现行版。现行正式版撤回后返回 null，不自动恢复更早口径。新版已经发布后禁止补发旧修订。

## F03 候选复核与通知

1. 使用 editionID 预览待审版本的 candidates。系统按同组织、同业务筛选有效主体和已接收主责的暂停商机。主体登记地址须包含辖区文本，暂停原因须命中原文关键词。候选返回主体名、暂停原因、命中词、复查时间以及主体、商机和主责的三个版本。地址缺失或简称未命中时需人工核实目录。系统不会因政策发布自动恢复商机。
2. POST /editions/{id}/decisions 提交 version、action、note。version 是情报审批状态版本，初始为 1，与原文 revision 分开。publish 可带人工勾选的 targets，最多 500 项。每项从候选复制 opportunityID、opportunityVersion、businessVersion、assignmentVersion。空列表只面向匹配订阅发布。待审版本允许 reject，已发布版本允许 withdraw，两者不带 targets。
3. 提交时在事务中复查当前权限、暂停状态和三个版本。信息变化或重复提交返回 409，需重新查询。发布后 impacts 保留当时的影响依据，读取时按当前归属重新鉴权。交接不会把历史作者改为新负责人。
4. 同一版本、同一动作、同一用户只生成一条站内通知。订阅者与选中商机负责人重叠时合并。撤回覆盖原接收人和当前已接收的负责人。通知只携带情报标识和操作，获取时校验本人会话与组织权限。阅读通知不会改变业务状态。情报通知使用独立收件箱，不占用 M14 的任务提醒周期。

未认证返回 401，动作或字段未授权返回 403，越区事件详情返回 404，列表和影响对象先过滤再分页。审计记录保留来源、请求、操作人及决定，访问日志不写入正文。实际 IAM 授权、来源许可和区域词表需在试点环境核实。
