# 通信中心与规则自动化 · M16、M17

本批合并实施规划第 14 章的阶段 7 和阶段 8。见[测试记录](../app/phase7-tests.md)、[渠道配置](../config/README.md)与 [Swagger](../swagger/swagger.json)。依赖迁移 000013 和已启用的 IAM。

每个操作都需要对应资源的动作权限和 read，数据范围取交集。通信另查目录及联系方式，规则另查目录、实际触发源和目标动作权限。时间使用 RFC 3339，标识使用 UUID。决定类请求提交 version、action、note，意见必填且最长 500 字。旧版本或非法状态转换返回 409，不可见对象返回 404，动作无权返回 403，渠道或录音未启用返回 412。除录音外，JSON 请求上限 128 KiB。会话与执行查询各返回最近 100 条可见记录。

## M16 通信中心

资源 `crm.communication`，前缀 `/api/v1/crm/communication`。

| 方法与路径 | IAM 动作 | 作用 |
| --- | --- | --- |
| POST /callers | identify | 识别当前用途下的可见来电候选 |
| POST /inbound | receive | 按渠道流水登记来电或来信 |
| POST /calls | dial | 预约人工外呼 |
| POST /replies | reply | 建立待审回复 |
| GET /sessions/{id} | read | 查询会话及处理状态 |
| GET /sessions | read | 最近一百次可见通信 |
| POST /sessions/{id}/reviews | review | 复核回复 |
| POST /sessions/{id}/stop | stop | 停止排队或人工接管 |
| POST /sessions/{id}/dispatch | dispatch | 执行到期发送或有限重试 |
| POST /sessions/{id}/reconcile | reconcile | 按原请求核对未知回执 |
| POST /sessions/{id}/recording | record | 登记已获许可的通话录音 |
| POST /sessions/{id}/transcripts | transcribe | 接收转写结果或人工补录 |
| GET /sessions/{id}/playback | play | 按次授权回放 |
| GET /sessions/{id}/export | export | 单独授权导出录音与转写 |
| POST /sessions/{id}/erase | record | 撤回录音许可并清除文件与转写 |
| POST /sessions/{id}/summaries | summarize | 提交人工纪要及承诺草稿 |
| GET /summaries/{id} | summary | 读取摘要和承诺 |
| POST /summaries/{id}/decisions | review | 复核摘要并明确承诺日期 |

### F01 来电和预约

callers 接收 value、purpose。按有效任职、联系方式用途和当前权限返回最多 50 个候选。共享号码须从候选中确认 personID 所对应的 contactID、businessID。陌生号码不自动建档。

inbound、calls、replies 共享字段 businessID、contactID、purpose、account、channel、externalID、dueAt。入站使用实际发生时间，外呼或回复使用预约时间。account 是渠道账号，externalID 是该账号下的外部流水或稳定的客户端请求号。同一组织、账号、方向、流水只存一份。重试必须保持原始字段，不能重新生成流水。

电话用 phone，正文留空。短信、邮件、微信分别用 sms、email、wechat，各自登记许可。消息 body 最长 4000 字。拒联与离任在同一事务清理相应的待处理动作，其他主体的有效任职独立。停止操作支持 cancel 和 takeover，适用于草稿、待发和明确失败的动作。已交给外部系统的动作须通过渠道处理。

### F02 录音与转写

录音须有 consent 凭据，且渠道配置批准了正数留存天数。只接受已登记的来电或已取得成功回执的电话。audio 使用 Base64，原始文件最多 4 MiB，请求体最多 6 MiB。录音和转写单独保存，播放仅返回录音，导出同时包含转写。到期即不可读，后台定期清除。erase 用于撤回录音授权，删除录音及转写并保留处理记录。

通过 transcripts 提交 version、state 和 text。transcribed 表示导入授权转写结果，failed 表示失败并填写简要原因，manual 表示人工补录。本次支持接收转写结果，未内置语音识别引擎。没有录音仍可独立填写纪要。

### F03 复核纪要和回复

摘要提交 content。人工登记承诺时填写 promise、promisorID，可选 dueAt。承诺人只能是通话联系人或坐席。也可提交 fromTranscript 为 true，此时另查转写权限，提取一条带说话人标记的承诺，例如 `坐席承诺：安排演示｜2030-01-02T09:00:00+08:00`。没有标记或存在多条承诺时需手工选择。仅说“下周”不会猜日期。摘要记录采用的转写版本。

不同人员以 approve 或 reject 复核。批准承诺须明确未来时间，允许审核人补充 dueAt。创建一条审核人负责的 M08 核实待办，原承诺人留在摘要中。驳回或无承诺不创建任务。摘要、录音、转写、回放及导出分权。

回复必须带 parentID，关联同一主体、同一联系人和同一用途的已收或已发会话。所有正文包括价格、合同、医保和费用信息，均须另一人审批。批准后进入 queued，驳回进入 rejected。

### 外发与对账

预约到期后由后台复查原用户状态、权限、任职和许可。也可由发起人提交 send。数据库先锁定并登记 unknown，提交事务后才调用渠道，回执写入新版本。并发重复请求不会二次调用。只允许在渠道明确返回未执行的 failed 后手动 retry，含首次最多 3 次，沿用同一幂等键。超时、断连、异常响应或进程中断保留 unknown，只能提交 reconcile 查回执。单次结果以最新会话为准。外部系统须持久化幂等键，详情见[网关约定](../config/README.md)。

## M17 规则与自动化

资源 `crm.automation`，前缀 `/api/v1/crm/automation`。

| 方法与路径 | IAM 动作 | 作用 |
| --- | --- | --- |
| POST /rules | define | 定义单步事件和时间条件 |
| GET /rules/{id} | read | 查看规则及版本 |
| POST /rules/{id}/simulations | simulate | 基于真实业务版本模拟命中 |
| POST /rules/{id}/reviews | publish | 独立审批发布规则 |
| POST /rules/{id}/activation | execute | 授权执行人启用发布版本 |
| POST /rules/{id}/stop | stop | 暂停或永久停用并取消积压 |
| POST /rules/{id}/runs | execute | 复查并执行当前命中事件 |
| GET /rules/{id}/runs | read | 查询最近一百次执行结果 |
| POST /runs/{id}/compensation | compensate | 补偿未完成动作或登记人工纠正 |

### F01 条件与动作

创建规则填写 orgID、businessID、lineID、name、startsAt、endsAt、delayMinutes、trigger、sourceID、action、title。执行窗包含开始，不包含结束。延迟按事件时点起算，可取 0 至 43200 分钟。触发源仅接受以下两种当前有效业务版本。任务、消息及规则执行记录都不能作为输入，从结构上切断循环。

| trigger | 条件 |
| --- | --- |
| policy | sourceID 为 M13 归并事件 ID，另填 opportunityID。复查人工发布的现行正式版、影响对象、辖区和当前暂停原因。撤回、未发布或不再匹配时不执行 |
| decline | sourceID 为 M12 指标来源，threshold 为正整数绝对下降量。选最新两个连续月份各自的最高已接收修订。缺报、不完整或月份不连续时不触发。当前值较前月下降达到门槛才执行 |

task 为执行人创建次日到期的 M08 核实待办，title 为任务标题。message 使用审批过的固定文本 title，另传 contactID、purpose、channel、account。只允许已授权的消息渠道，不能自动拨号。每条规则只做一步。

### F02 模拟和发布

draft 经 simulate 进入 simulated，返回事件、基准、修订号、命中结果及原因，不产生业务动作。另一人以 approve 或 reject 复核，消息另需通信 review 权限。发布者不能作为执行人。执行人以 activate 启动 approved 规则，登记其稳定用户 ID。每次变更将 version 加一，模拟后可读取规则详情获得新版本。

### F03 执行、补偿及停用

后台启动时及每轮结束一分钟后扫描活动规则和到期队列，按记录的执行人重新查询 IAM。也可调用 POST runs 立即检查，当前未命中返回 409。规则、触发版本 ID、动作联合防重。重复命中复用原记录，补偿后同一事件不会再执行。当前版本轮询会合并两次扫描之间的中间修订。

pause 或 disable 会在事务内清除相应待发动作。暂停后必须重新模拟、审批、激活。停用不可恢复。交付前再核实触发版本和基准，过期积压标为 superseded。执行记录的 queued 表示曾创建队列项，最终结果按 communicationID 查询。

执行人以 compensate 补偿，未开始的任务或待发消息可取消。结果未知须先对账。已发送或已开始处理时登记 correction，由人工纠正，保留原任务或回执。规则和通信变更均按资源、版本、操作者及请求号记录在 crm_pilot_changes。
