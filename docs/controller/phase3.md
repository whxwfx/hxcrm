# HXCRM 阶段 3 · 销售闭环与工作台

覆盖 M06、M07、M08、M09、M14 共 15 项功能。下文路径相对于 `/api/v1/crm`。见 [Swagger](../swagger/swagger.json)、[响应及分页](README.md) 和[测试记录](../app/phase3-tests.md)。

## 接入与数据边界

按 [M01](crm.md) 配置独立 IAM，给服务登记 `crm.sales`。请求使用用户 Bearer 令牌。新主责自动登记到 M01，不用另行创建。数据库正向迁移为 000007 和 000008。

| crm.sales 动作 | 操作 | 额外条件 |
| --- | --- | --- |
| read | 目录、线索、商机、活动、行动、客户、工作台、收件箱及本人提醒偏好 | 个人工作台、提醒和回执始终按登录人过滤 |
| allocate | 新建业务目录、分配及回收线索、增删客户或商机协作者 | 需要目标组织范围 |
| write | 创建线索、认领评估、转化、新建及推进商机、失单重启 | 已认领线索限本人操作。商机推进与重启需要是当前主责或协作者 |
| certify | 核实赢单、创建客户、调整等级及业务状态 | 给凭证核验主管授权。建档需要目标组织范围 |
| follow | 记录沟通、新建和处理行动 | 履约限已接收的负责人 |
| attachment | 上传和读取附件正文 | 同时有 attachment 字段授权、完整活动权限且未过期 |

- read 使用整体字段授权 `id,businessID,line,source,owner,members,lead,opportunity,forecast,customer,evidence,activity,participants,tasks,notices,history`。其他动作同时校验 read。主体和参与人叠加 `crm.directory/read` 的 id 范围。
- self 只看本人主责、有效协作、本人未关联项目的活动及可见主体上的待认领线索。org、org_tree 和 all 允许读取授权组织内或全局数据。只应对需要相应范围的人员授予部门及全局权限。
- 联系行动还检查 `crm.contact/read` 的 id、purpose、refused、expiresAt 和人员范围。无联系权限时普通拜访和待办仍可用。联系内容不返回号码。建立和执行联系行动时，任职和许可均需覆盖当前及计划联系时间，任职结束日和许可截止时刻不包含在内。任职提前结束后，超期的行动不发新提醒，仍可取消。
- 读写使用当前会话，不接受操作者、部门权限或协作范围等身份声明。未登录 401，无权 403，不可见详情 404，重复业务、期间或版本冲突 409，接收人状态不符 412，IAM 故障 503。新建成功返回 200 和 data.id。请求体默认上限 64 KiB。
- 列表使用 page 和 pageSize，默认 1、20，每页最多 100 条。时间用带时区的 RFC3339，from 包含起点，until 排除终点。线索、商机、客户、行动详情包含版本历史。业务 version 与 M01 的 assignmentVersion 分开递增。

## M06 业务与线索

1. `GET /sales-lines` 列出业务目录。用 `POST /sales-lines` 新建同组织内名称唯一的业务及来源。stages 缺省为下例顺序，可按顺序省略中间阶段，首尾保持 needs 和 signing。
2. `POST /leads` 传 businessID、lineID、source。source 须来自所选目录。可选 batchID、rowNo 必须成对传入。此时还需 `crm.import/read` 的批次所属组织范围，并匹配 [M02](phase1.md) 中该主体的有效原始行。回退会保护已关联销售记录的主体。
3. `GET /leads` 可按 businessID、lineID、ownerID、state 查找。`GET /leads/{id}` 查看来源及当前可见的目标商机。
4. `POST /leads/{id}/allocation` 传 version、note 和 ownerID，指定在用的 IAM 用户。ownerID 为 null 或省略表示回收。回收后重新开放认领。
5. `POST /leads/{id}/actions` 传 version 和 action。claim 认领，assess 评估，defer 暂缓，resume 恢复，invalidate 判定无效。除 claim 外均需 note。暂缓还须 resumeWhen。恢复或重新分配开始新一轮，旧记录保留。
6. `POST /leads/{id}/convert` 只允许负责人转化 assessing 线索，传 version、needs、nextStep，可加 decisionChain。重试返回原商机 ID，前提是该用户仍可读取目标。并发操作由事务锁和唯一索引保护。

```json
{
  "orgID": "11111111-1111-4111-8111-111111111111",
  "name": "处方",
  "sources": ["授权名单", "拜访"],
  "stages": ["needs", "demo", "negotiation", "signing"]
}
```

同主体同业务已有未关闭线索或进行中、已暂停商机时，重复创建返回 409。应先查看现有机会并申请协作。不同业务允许并行。

## M07 商机与销售阶段

`POST /opportunities` 支持从可见主体直接建商机，传 businessID、lineID、needs、nextStep，选填 decisionChain。`GET /opportunities` 支持 businessID、lineID、ownerID、state、stage、from、until。时间范围按复查日筛选，例如 `?state=paused&lineID=...`。`GET /opportunities/{id}` 返回阶段、来源线索、决策链、下一步及协作者。

`POST /opportunities/{id}/actions` 每次携带当前 version 和以下 action。

| action | 必需字段及结果 |
| --- | --- |
| confirm | needs、decisionChain。记录需求及人工确认的决策链 |
| advance | stage、nextStep。按模板向前推进，须已有决策链。跳过模板中的阶段需 note |
| forecast | amountCents 非负整数分、probability 为 0–100 整数、expectedAt 为预计成交时间 |
| pause | note、未来的 reviewAt。只暂停该条商机 |
| resume | nextStep。恢复原阶段 |
| lose | note。保留失单记录 |

`POST /opportunities/{id}/win` 在 signing 阶段由有 certify 权限的人员提交 version、签署凭证 evidence 和成交条件 conditions。赢单不会自动创建客户或产生上线数量。`POST /opportunities/{id}/restart` 以失单记录的 version、needs、nextStep 和可选 decisionChain 新开一条商机，previousID 指向原商机。每次失单只允许一次直接重启。

## M08 跟进、附件与行动

- `POST /activities` 传 businessID、kind（meeting、visit、call、message、note）、已发生的 occurredAt 和 summary。可附 objection、participants 人员 ID 数组、opportunityIDs 数组和 customerID。人员和项目各最多 50 个，关联项目必须属于同一主体。
- `GET /activities` 支持 businessID、lineID、opportunityID、customerID、kind、from、until。lineID 按已关联商机的业务筛选。多项目会议在时间线只计一次。`GET /activities/{id}` 查单次记录。若只可见部分关联，partial 为 true，只返回可见关联与活动基本信息，隐藏正文、异议、人员、附件和派生任务。
- `POST /activities/{id}/attachments` 提交 name、purpose、未来的 expiresAt、Base64 编码的 content。解码后最多 2 MiB，请求体最多 3 MiB。`GET /attachments/{id}` 逐次鉴权，返回元数据及 Base64 内容。文件存于 PostgreSQL，过期立即不可读，后台定期清理。只上传获授权的必要材料。
- `POST /actions` 传 businessID、kind、title、dueAt，选填 remindAt（默认截止时间）、activityID。kind 支持 commitment、visit、todo、contact。每个承诺单独建一条 commitment 且必须关联活动。联系任务要有 contactID、purpose，校验在职、用途、有效期和拒联状态。此处只安排人工工作，不自动呼叫。
- `GET /actions` 按 businessID、activityID、ownerID、state、kind、from、until、overdue 查询。时间按截止时间筛选。`GET /actions/{id}` 查询行动。`POST /actions/{id}/status` 传 version、action（start、complete、cancel）。取消须 note。逾期随当前时间计算。

## M09 客户与交接

采用规划第 17 章建议。主管核实后用 `POST /customers` 提交 businessID、lineID、ownerID、tier、proofType、evidence。可使用 historical 历史业务证明、effective 生效合同凭证、exception 已批例外。historical 和 exception 由主管人工核实。新建和 verify 选择 effective 时，evidence 填合同编号，另需 `crm.commerce/read`。写入时核对当前可见的同主体同业务合同，要求已签署、处于 active 且在生效区间内。不匹配或不可见均返回 404。核验时的合同 ID 和版本写入审计快照。此前人工核实的存量记录保持原样。[阶段 4](phase4.md) 登记合作时复查有效合同或已批例外。每个主体只有一份客户主档。

`GET /customers` 支持 businessID、lineID、ownerID、state。`GET /customers/{id}` 返回客户及分业务凭证、状态、主责与协作者。`POST /customers/{id}/actions` 传 version、action、note。tier 需新等级 tier，verify 需 lineID、proofType、evidence 以增加或重新核准已终止的业务。pause、resume、end 需 lineID。只有最后一项业务结束才转 historical，单项暂停保留客户身份。

商机、客户、行动使用各自的 responsibilityID。交接复用 [M01 主责流程](crm.md)，用 assignmentVersion 调用 transfer，接收人以新的主责版本 accept。停用后可先按 ownerID 盘点和 release-inactive。客户交接不自动变更各业务商机和任务的负责人。旧作者不变，旧负责人失去专属权限，其他独立授权仍按当前策略判断。

`POST /responsibilities/{id}/members` 用商机或客户的主责 ID，传 version（主责版本）、userID、remove。默认加入，remove 为 true 时移除。交接时清除原协作者，主管按需重授。停用释放也撤销该用户在授权范围内的协作权限。

## M14 站内提醒与工作台

- `GET /workbench` 汇总本人未完成、今日到期、逾期和未读数，附本人行动分页，默认只列未完成。筛选参数同 /actions，负责人固定为本人，汇总值不随分页筛选变化。
- `GET /reminder-settings` 查询本人设置，`PUT /reminder-settings` 全量替换。frequency 支持 once、hourly、daily、off，offsetMinutes 是 UTC 分钟偏移（−720 至 840）。quietStart、quietEnd 为本地午夜起的分钟数，左闭右开，可跨午夜，相等时不静音。初始值为一次、UTC+8、无静音。
- Fx 启动时及之后每分钟扫描到期行动。发送前复查 IAM 账号、策略、归属及有效联系方式。静音期间延后处理，停用或无权用户跳过，故障后重试。同一任务、接收人、周期只写一条站内提醒。
- `GET /inbox` 仅显示本人当前可见提醒。`GET /inbox/{id}/target` 重新校验目标及当前主责。`POST /inbox/{id}/read` 幂等标记已读。查看、已读和完成是三个独立操作。任务转交后原收件人的链接失效。

```json
{"frequency":"daily","offsetMinutes":480,"quietStart":1320,"quietEnd":480}
```

上例每天最多一次，22 点至次日 8 点免打扰。阶段 3 只使用站内渠道。
