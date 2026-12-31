# HXCRM 阶段 2 · M05 品牌与关系

R05 的三个功能共用一套有方向、可核实、可回看的关系记录。路径以 `/api/v1/crm` 为前缀，使用 IAM Bearer 令牌和[标准响应](README.md)。字段以 [Swagger](../swagger/swagger.json) 为准。另见[测试记录](../app/phase2-tests.md)。

## 权限与数据范围

在[阶段 0 服务登记](crm.md)及[阶段 1 目录](phase1.md)基础上增加对象 `crm.relationship`。每个请求先校验会话及对应动作，再以同一用户检查 `crm.directory/read` 的 `id,name`。任一策略拒绝或无有效范围即拒绝。IAM 不可用时返回 503。

| 动作 | 接口 |
| --- | --- |
| read | GET /brands、GET /brands/{id}、GET /relations、GET /relations/{id}、GET /relation-paths |
| write | POST /brands、POST /relations、POST /relations/{id}/evidence、POST /relations/{id}/end |
| verify | POST /relations/{id}/review |

关系 read 字段整体授权为 `id,orgID,ownerID,name,from,to,kind,ratioBPS,participationScope,startDate,endDate,discoveredAt,state,version,proofVersion,evidence,history,actorID,requestID,createdAt`。证据及历史字段应仅授予有权查证的用户。核实由 verify 权限控制。

- 品牌和关系按创建人 self 或 IAM 返回的 org、org_tree、all 范围过滤。主体、人员还须满足目录的独立范围。两端必须在同一组织，关系归属由服务端确定。
- 先过滤关系及两端，再统计、分页或计算路径。无权读取的详情与不存在的记录都返回 404。关联不会授予联系方式查看权。
- 请求体最多 64 KiB，未知字段、非法期间、非法方向等返回 400。写入成功返回 200，新建返回 `data.id`。修改携带当前 version，过期版本或期间重叠返回 409，应重新读取详情。
- 创建、补证、核实、驳回、结束与主体注销产生的变更在同一事务中记录版本、操作人和请求号。鉴权后的操作日志保留请求号、操作者、路由和结果码，成功的路径请求另记录节点标识、查询条件、路径标识和规模。日志不记录证据正文、名称和令牌。实际数据的用途、授权和留存须在投产前核定。

## F01 品牌持有和参与

`POST /brands` 请求为 `{"orgID":"<组织 UUID>","name":"康宁"}`，创建需要组织写入范围。列表支持 search 模糊查找，所有分页列表使用 page、pageSize，默认 1、20，单页上限 100。品牌使用独立 UUID。持有人和成员都通过 `POST /relations` 登记。

| kind | from → to | 说明 |
| --- | --- | --- |
| holder、operator、franchise、license | business → brand | 分别为持有、运营、加盟、获授权 |
| equity | business 或 person → business | 直接持股。可选 ratioBPS，整数 1–10000，7500 表示 75% |
| control | business 或 person → business | 独立控制事实，需单独登记和核实 |
| association | business 或 person → business | 成员指向协会。协会使用机构主体档案 |

品牌参与可选 participationScope（最多 200 字），用于限定区域或场所等范围。同一主体可以参与多个品牌。范围只作说明，不从主体自动推算门店。相同双方、方向、类型及范围的非驳回记录期间不可重叠。变更品牌时先结束原期间再建立新关系。查询品牌成员使用 `GET /relations?nodeType=brand&nodeID=<品牌 UUID>&state=verified&on=2026-01-01`。

## F02 股权、实际控制与核实

以下为合成示例，端点须替换为已经登记的 ID。首次登记用 `POST /relations`。

```json
{
  "kind": "equity",
  "from": {"type": "person", "id": "11111111-1111-4111-8111-111111111111"},
  "to": {"type": "business", "id": "22222222-2222-4222-8222-222222222222"},
  "ratioBPS": 7500,
  "startDate": "2023-01-01",
  "evidence": {
    "source": "授权登记材料",
    "basis": "出资人名册第 2 页",
    "confidence": 90,
    "inferred": false,
    "discoveredAt": "2024-01-01T00:00:00Z"
  }
}
```

初始状态为 pending、版本 1。source 为来源（最多 200 字），basis 为依据摘要或档案定位（最多 1000 字），confidence 为 0–100 的整数，inferred 必须明确填写，discoveredAt 不得晚于当前时间。核实人员负责检查证据真实性。

| 操作 | 请求体与结果 |
| --- | --- |
| POST /relations/{id}/evidence | 传 version 和与上例同结构的 evidence。新增证据保留旧版本，已核事实仍沿用原采信依据 |
| POST /relations/{id}/review | `{"version":1,"decision":"verify","proofVersion":1,"note":"已核对原件"}` 只能采信该关系下的直接证据。可改采其他直接证据 |
| POST /relations/{id}/review | `{"version":2,"decision":"reject","note":"依据已撤销"}` 驳回后退出路径。历史保留，重新登记须开新记录 |
| POST /relations/{id}/end | `{"version":2,"endDate":"2026-02-01","note":"加盟到期"}` 结束日不再生效，已有结束日只能提前 |

`GET /relations` 支持 nodeType 与 nodeID 成对过滤任一端，以及 kind、state（pending、verified、rejected）筛选。详情的 changes 按版本升序，proofVersion 指向被采信的证据版本。主体注销同步封存仍有效的关系，若存在当日或未来开始的未驳回关系，需先处理冲突。导入回退保护两端的历史引用。

S02 中两家药店的共同股东只产生两条 equity。若有实际控制线索，另建 control。推断材料只能作为待核线索，补充直接证据并经人工核实后才会在路径中显示。持股比例、共同股东、任职及品牌参与均不会自动产生控制事实。

## F03 时点与路径

关系列表、详情及路径可组合以下时间条件。日期格式为 YYYY-MM-DD，时间戳为 RFC3339，时区中的加号应编码为 %2B。

| 参数 | 语义 |
| --- | --- |
| on | 业务有效日，按 [startDate, endDate) 筛选。路径默认 UTC 今天，列表与详情默认全部期间 |
| asOf | 以服务端记录时间为止回放关系版本，晚录入的历史凭据也不可见 |
| discoveredBy | 按证据发现时间及核实、结束等实际操作时间回放。遇到当时尚未知的版本即停止，避免引用后来的依据 |

访问权限始终按当前 IAM 校验。时点回放针对关系与证据，节点展示当前档案名称。例子中的两个业务主体可分别替换为起点和终点。

```sh
curl -G "$BASE/api/v1/crm/relation-paths" -H "Authorization: Bearer $IAM_ACCESS_TOKEN" \
  --data-urlencode "fromType=business" --data-urlencode "fromID=$LEFT_ID" \
  --data-urlencode "toType=business" --data-urlencode "toID=$RIGHT_ID" \
  --data-urlencode 'depth=3' --data-urlencode 'nodeLimit=100'
```

只传起点可展开邻域。可选终点需要同时提供类型及 ID。搜索在可见的 verified 有效关系上双向进行，保留原方向，每个节点只扩展一次。depth 为 1–3，默认 3。nodeLimit 为 2–100，默认 100，另有 300 条边上限。

- nodes 为可见节点，edges 的 relation 与 proof 分别表示事实和采信依据。path 为从起点到终点的最短路径之一，按经过顺序返回边 ID。
- 两个主体间的 commonShareholders 仅来自返回子图中同时直接持股的人员或企业。S07 的协会引荐可通过两条 association 查到。未核实或不可见的记录不参与推导。
- truncated 表示触发节点或边上限。空路径表示在本次可见范围、层数及上限内未找到路径。完整图谱与间接持股计算不在阶段 2 范围内。
