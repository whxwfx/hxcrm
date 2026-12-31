# HXCRM 阶段 1 后端 · 名单、商业主体与人员

对应 R02–R04、M02–M04 的九项任务。下文路径相对 `/api/v1/crm`。接口字段见 [Swagger](../swagger/swagger.json)，统一响应及错误见 [控制层](README.md)。所有接口使用 IAM 用户 Bearer 令牌，不接收客户端传入的操作者。

## 环境和权限

沿用 [M01 接入说明](crm.md)。IAM 服务登记对象在原列表上增加 `crm.import,crm.directory,crm.contact`。登记服务后，还需给用户配置动作、范围及字段。迁移 000004 和 000005 由启动程序与独立迁移命令共用。CRM 不连接 IAM 的数据库。

| 对象 | 动作 | 权限边界 |
| --- | --- | --- |
| crm.import | configure、preview、commit、read、review、rollback | 数据按 org、org_tree 或 all 分区。提交及取消只允许批次创建人。复核者必须与创建人不同 |
| crm.directory | read、write | 主体、场所、人员和关联使用同一资源目录。self 匹配创建人，org 和 org_tree 匹配 IAM 返回的组织。新建档案须能写目标组织，关联两端都必须可见且同组织 |
| crm.contact | read、write | 独立核验联系人所属范围，按用途查询。普通档案、任职和角色响应不含个人联系方式 |

字段采用整体授权。以下为 IAM `authz/policy` 请求的字段，任一字段未允许将拒绝该次操作。

- 资源目录 read 使用 `id,orgID,ownerID,name,code,phone,address,source,status,version,revisions,qualifications,operations,affiliations,roles`。
- 联系方式 read 使用 `id,channel,value,purpose,source,preferred,refused,expiresAt,version`。
- 导入 read、preview、commit、review 使用 `source,batch,raw,businessID,name,code,address,phone,result,evidence`。名单只支持单位档案和单位公示电话。个人号码须通过单独的联系人授权流程登记。

首版以 IAM 组织表示授权区域，创建人作为资源的初始负责人。列表页参数为 page 和 pageSize，默认 1 和 20，最大 10000 和 100。日期采用 YYYY-MM-DD，时间戳采用带时区的 RFC3339。以下样本全部为合成数据。

## M02 导入与治理

### F01 来源与映射

`POST /import-sources` 登记来源，`GET /import-sources` 分页列出。示例中的组织、授权依据和到期时间应按实际许可填写。来源映射固定，授权或列定义变化时登记新来源，旧批次仍有原映射。

```json
{
  "orgID": "11111111-1111-4111-8111-111111111111",
  "name": "药店试点合成名单",
  "permission": "内部测试样本",
  "purpose": "测试重复导入",
  "expiresAt": "2027-12-31T00:00:00Z",
  "mapping": {"name": "名称", "code": "代码", "address": "地址", "phone": "电话"}
}
```

映射左侧是系统字段，右侧是上传列名。必须映射 name，不能重复使用列名。未授权列会使整个请求失败。到期后不再提供原始行内容，禁止继续写入和采信。后台启动时及每小时清理过期原始行和到期联系方式值。主档、采信版本和操作证据采用独立留存口径，生产上线前仍需审批。

### F02 预览与复核

`POST /imports/preview` 提交 sourceID、collectedAt 和 rows，rows 为以来源列名为键的字符串对象数组。也可直接提交 [CSV 样本](sample-directory.csv)。UTF-8，可带 BOM，首行为列名。单批 1–20000 行，上传请求体上限 20 MiB。

```sh
curl -H "Authorization: Bearer $IAM_ACCESS_TOKEN" -H 'Content-Type: text/csv' \
  --data-binary @docs/controller/sample-directory.csv \
  "http://127.0.0.1:8080/api/v1/crm/imports/preview-csv?sourceID=$SOURCE_ID&collectedAt=2026-12-01T00:00:00Z"
```

预览返回 data.id，不写业务主档。重复上传保留独立批次，同来源相同内容按行序和标准化 JSON 指纹识别，详情 repeat 为 true。

| 请求 | 用途 |
| --- | --- |
| GET /imports | 分页查询批次 |
| GET /imports/{id} | 查询状态、进度和 counts，预览时按计划统计，提交后按实际结果统计 |
| GET /imports/{id}/rows | 查看原始行、指纹、计划、结果、冲突原因、目标及版本。result 可筛选 create、update、skip、review、failed、rollback_review |
| POST /imports/{id}/review | 对已完成批次的 review 行独立复核，提交 rowNo、decision、evidence |

- 登记码去首尾空格并转大写。未命中时新增，同名异码分开。缺码只生成候选。主体名称缺失或登记号格式错误记 failed。
- 同码同名只补未锁定的空字段，相同内容跳过。批内相同记录跳过，同码不同内容、名称冲突、电话或地址冲突、预览后写入目标变化转复核。跨范围冲突不返回其他区域的标识和详情。
- 复核可选 skip、create、link、apply。link 和 apply 需给出 businessID 和当前 version。link 仅确认映射，apply 经人工举证更新字段并保存版本。非空代码不得跨码关联。人工维护的电话与地址受保护，包括主动清空的字段。需修正时使用主体编辑接口。

### F03 提交、取消、续跑与回退

`POST /imports/{id}/commit` 将批次从 preview 或 paused 切换到 processing。后台按 500 行分段，在每段写入前用服务凭据实时复核提交人的 commit 权限与数据范围。IAM 暂不可用时等待重试，授权撤销或授权期结束转 paused。服务重启自动扫描 processing 行。运行标识和 processed 游标共同防止重复提交。

`POST /imports/{id}/cancel` 暂停后续处理，保留已提交的记录，再次 commit 续跑。新一轮操作须重新通过会话验证。completed 批次的 create、update、skip、review、failed 之和等于 total。处理中剩余记录计入 pending。

`GET /imports/{id}/rollback-impact` 预览影响，`POST /imports/{id}/rollback` 在同一事务中重查并回退 completed 或 paused 批次。affected 是写入行数，blocked 是受保护行数，另列后续改动及关联资质、经营期间、任职的主体数量，类别可能重叠。新增项保留审计版本并从活动目录移除，更新项追加恢复版本。发生后续修改或存在关联的记录保留原状，使用 result=rollback_review 对账后人工处理。已回退批次不能续跑。

## M03 主体与场所

| 任务 | 接口 | 约束 |
| --- | --- | --- |
| F01 | POST /businesses，PATCH /businesses/{id} | 登记需 orgID、name、evidence。编辑需 version、evidence，允许改名、地址、单位电话，注销单独提交 cancel=true |
| F01 | POST /businesses/{id}/qualifications | 资质类型、编号、依据、生效日和可选有效期，截止日包含在有效期内 |
| F02 | POST /locations，POST /locations/{id}/operations，POST /operations/{id}/end | 地址不唯一。经营期间关联固定主体，换经营者先结束旧期间，再创建新期间 |
| F03 | GET /businesses，GET /locations，GET /businesses/{id}，GET /locations/{id} | search 查当前名、曾用名或代码，场所按名称或地址查。详情包含历史，on 可按日期筛选有效关联 |

登记号兼容不同登记体系，首位为字母或数字，共 2–64 位字母、数字或连字符。仅作文本规范化及唯一性检查，不验证证照真伪。人工缺码建档使用内部 UUID。注销保留原档和曾用名，结束在营、在职关联；若存在当日或以后才开始的关联，拒绝产生空期间。

## M04 自然人与任职

| 任务 | 接口 | 约束 |
| --- | --- | --- |
| F01 | POST /people，GET /people，GET /people/{id} | 登记 orgID、姓名和来源。search 按姓名检索。相同号码不能作为合并依据 |
| F01 | POST /people/{id}/contacts，GET /people/{id}/contacts，PUT /contacts/{id}/preference | 渠道 phone、sms、email、wechat，电话与短信许可独立。必填来源、许可用途和到期时间。查询必须给 purpose，可附 affiliationID 校验当前任职。偏好更新带 version，拒联后隐藏值，普通偏好更新不能撤销拒联 |
| F02 | POST /people/{id}/affiliations，POST /affiliations/{id}/end | 一人多处任职。结束只影响指定记录，历史仍可查 |
| F03 | POST /affiliations/{id}/roles | 在有效任职上标明 businessLine、role、evidence，通过主体或人员详情查看 |

经营和任职采用左闭右开日期区间，endDate 是首个不生效日期。按 UTC 自然日判断当前有效性。同一场所、同一人员在同一企业的相同部门职务分别禁止期间重叠。详情的 on 参数仅筛选关系和资质，不回放历史主档字段，主档变更见 revisions。

## 验收

运行 `./scripts/test-backend.sh` 验证不依赖数据库的用例。指定一次性 PostgreSQL 的 `IAM_TEST_DSN` 后运行 `./scripts/test-backend.sh --with-db --race`。测试使用隔离 schema、模拟 IAM 和自制名单。详见 [测试记录](../app/phase1-tests.md)。
