# 阶段 6 · M15 AI 助手

对应 CRM-M15-F01 至 F03，验收见[后端测试记录](../app/phase6-tests.md)。迁移 `000012_crm_assistant` 依赖前五阶段。所有请求使用 CRM 的 Bearer 令牌和统一响应格式。调用者身份来自 IAM。

## 路由与授权

前缀为 `/api/v1/crm/assistant`。在 IAM 注册资源 `crm.assistant`，逐项授予操作、读取和工具权限。建议及用量只对发起人开放，即使主管可查原商机也无法取得下属的建议。

| 方法与路径 | 动作 | 输入与返回 |
| --- | --- | --- |
| POST /context | read | 预览授权范围内的 facts，不调模型、不保存草稿 |
| POST /suggestions | generate | 按相同入参生成一份建议，返回 pending 或 manual |
| GET /suggestions/{id} | read | 重新核查证据、权限和状态 |
| POST /suggestions/{id}/manual | generate | 提交 version、title、kind、refs，补齐手工草稿 |
| POST /suggestions/{id}/decisions | decide | 提交 version、action、note，确认时增加 dueAt |
| GET /usage?lineID={业务ID} | usage | 本人该业务的请求、推理次数、令牌数、费用及有效采纳数 |

除 read 以外的动作还需 read。每次读取证据或审批时都要求相应 `use_<tool>`，叠加主体目录、原模块的动作、字段和行范围。确认还需 `crm.sales` 的 read、follow。访问本人以外的建议、不可见对象或无有效依据的目标返回 404，动作未授权返回 403。禁止代传用户、组织、工具指令和任务归属。请求体上限 64 KiB。

## F01 · 最小上下文

预览和生成均提交 tool、businessID、lineID、subjectID。除政策分析外不传 opportunityID。每次选择一个主体及一个目标，批量筛选仍使用各业务模块的授权查询。

| tool | subjectID | 原始依据与条件 |
| --- | --- | --- |
| profile | 商机 | M07 进度、需求、下一步、暂停原因及主责版本 |
| relationship | 目标主体 | M05 最多三跳可见路径。按原方向逐边列出来源、凭据版本和依据。未核实边、受限邻居以及访问节点统计均不返回。共同股东不能证明共同控制 |
| policy | 情报正式版本 | 另传 opportunityID。M13 人工发布且已确认影响，核实原文来源、现行版、辖区、业务与当前暂停原因 |
| activity | 跟进记录 | M08 关联本业务商机的摘要和异议。多项目会议必须全部可见 |
| visit | 客户 | M09 有效客户业务、级别、地址、关联的最近可见跟进。无可见记录时提示核实间隔 |
| contract | 合同 | M10 可见的已签署且未到期合同，列明编号、版本、截止时间、条款和已记录的未履约事项 |
| market | 市场快照 | M18 目标行、覆盖口径与时间。执行组织级授权，分母未知时不估算剩余总量 |

## F02 · 画像和建议

facts 从 1 开始编号，首项用于辨识主体。refs 引用第 2 项及以后的有效证据，不能重复。profile 是按引用顺序选择的证据，含对象 ID、版本、出处与内容。政策和引荐须展示完整依据。title 与 kind 是待核对的行动预览。

CRM 将工具名、编号和受控状态标签发送给 HXGoAI。主体名称、业务 ID、地址、联系信息、条款、会议原文和 IAM 令牌留在 CRM。模型只返回编号与候选动作，CRM 核对工具与动作的对应关系并生成标题。每次最多一次同步调用，输出上限 192 个令牌。未开放模型回调、代理写入或通信渠道。

[配置](../config/README.md)留空时返回 manual 与 unconfigured。超时、服务异常、计费信息缺失、超额、错误结构和虚假引用分别记为 timeout、unavailable、missing_usage、budget、invalid_output、invalid_evidence。手填必须给出有效 refs、1 至 500 字的 title 和 todo 或 visit。补录转 pending，保留原失败原因，仍需独立确认。

用量按已保存建议和业务线汇总。费用单位为人民币微元，按总令牌数乘每千令牌单价向上取整。有效采纳仅统计 confirmed 且非手填的建议。costPerConfirmedMicros 为总费用除有效采纳数取整，无有效采纳时为 null。超时未回传用量或推理期间证据变化导致未落库的调用须对照 HXGoAI 账单。

## F03 · 人工决定

- confirm 只接受 pending。dueAt 是未来 RFC 3339 时间，默认到期提醒。拜访与本人同一时刻的可见未完成行动冲突时可调整时间重试。成功后返回 confirmed 和 taskID，沿用 M08 行动及 M01 主责登记。不会恢复商机、修改合同或外发消息。
- reject 可驳回 manual 或 pending，只记录建议处理结果。invalidate 标记已采纳建议无效，保留 taskID 供人工纠正。已创建的行动仍按 M08 权限处理。
- 处理意见 note 必填，最多 500 字。每次处理都回传最新 version。重复提交、旧版本、证据已改变或日程冲突返回 409。草稿暂按 24 小时有效。读取时发现过期则隐藏原文，未采纳草稿返回 expired。失去原对象权限、路径或现行政策后拒绝读取。
- 建议保存模型、模板版本、来源快照、用量、创建时间、发起人、决定人、请求号和结果。历史写入销售变更表，访问日志只记录操作元数据。

示例为提交前已核对建议版本的确认请求。

```json
{"version":1,"action":"confirm","note":"已核对原始材料","dueAt":"2030-01-05T10:00:00+08:00"}
```

关系工具对起点、终点、中间节点和关系边同时应用助手动作、助手读取、工具及源数据的适用范围。先过滤再查路径、限量和抽取依据，读取旧建议和采纳时仍按当前权限复查。
