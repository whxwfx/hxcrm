# HXCRM 阶段 0 · IAM 与交接

范围为 R01 / M01 / F01–F03，覆盖 S09 的身份和责任关系。沿用 IAM 的登录、退出和停用。CRM 只保存业务对象的 UUID、归属、操作人和版本记录。此时可用合成对象演练，登记主责不会创建合同、客户、商机或业务任务，也不授予这些对象的正文访问权。

## IAM 登记与配置

CRM 只接受绑定应用的 IAM 客户端会话。中心令牌、旧版未绑定服务和跨应用委托令牌均不能登录 CRM。以下以应用编码 `crm`、服务受众 `hxcrm-api` 为例。应用令牌的受众是 `app:crm`。旧的三项配置无法启动，需一次性替换。

### 在 IAM 中登记

使用包含应用会话迁移 000044、000045 的版本。启用身份 HTTP 和服务路由，将 CRM 实际直连来源加入 `IAM_SERVICE_ALLOWED_CIDRS`，内网提供 HTTPS。下列命令供环境管理员在 IAM 上执行，服务和 Web 客户端的秘密各自只显示一次。

```sh
./hxiam admin ./config/data app create --operator "$OPERATOR" --code crm --name HXCRM --policy assigned
./hxiam admin ./config/data app client-create --operator "$OPERATOR" --code crm --name crm-web --kind web --confidential --redirect-uri https://crm.example/api/v1/sso/callback
./hxiam admin ./config/data service-client create --operator "$OPERATOR" --name hxcrm-api --application crm --objects 'crm.*' --read-users
./hxiam admin ./config/data app member-add "$USER_ID" --code crm --operator "$OPERATOR"
```

应用资格、角色动作、数据范围和字段授权分别设置。当前 IAM 的 `permissions/declare` 及 `users/permissions` 只识别应用编码与冒号命名空间，`authz/policy` 的 Resource 校验只接受点分资源。CRM 通过 IAM 管理端配置以下各阶段的点分权限、数据范围和字段规则。不要把 `crm.directory` 改成 `crm:directory`，也不能只给应用默认角色。若使用其他应用编码，实际 IAM 资源的首段同步替换。服务须允许查询 `events` 和 `tasks`，用于当前用户的运维入口判断。

### CRM 配置

```dotenv
IAM_APPLICATION=crm
IAM_AUDIENCE=hxcrm-api
IAM_BASE_URL=https://iam.internal
IAM_SERVICE_ID=<服务 ID>
IAM_SERVICE_SECRET=<服务密钥>
IAM_TOKEN_ISSUER=https://identity.example
IAM_LOGIN_URL=https://identity.example
IAM_CLIENT_ID=<机密 Web 客户端 ID>
IAM_CLIENT_SECRET=<Web 客户端密钥>
IAM_REDIRECT_URI=https://crm.example/api/v1/sso/callback
```

服务凭据只进入后端。可选的 `IAM_TOKEN_ISSUER` 对应 IAM 的 TOKEN_ISSUER，配置后 SDK 会先从内网地址的 `/.well-known/jwks.json` 取公钥做本地验签。所有请求仍要通过实时会话校验。纯原生应用 API 可省略最后四项，浏览器端须一起配置。整组留空可启动但不放行受保护请求。若经过代理，配置 `SERVER_TRUSTED_PROXIES`，确保真实地址参与同网判定。CRM 使用独立的 PostgreSQL 和 DATABASE_DSN。

### 登录、续期与退出

1. Web 管理端或 Flutter Web 与 CRM API 部署在同一 HTTPS 源，浏览器打开 `GET /api/v1/sso/login`。CRM 用 10 分钟临时 Cookie 保存 state 和 PKCE 校验值，跳转身份中心 `/user/sso`。
2. IAM 登录成功后返回已登记的 `GET /api/v1/sso/callback?ticket=…&state=…`。CRM 校验 state 并兑换一次性票据，设置 Secure、HttpOnly、SameSite=Lax 的主机 Cookie 后返回站点根路径。反向代理日志须去掉查询串。每个部署使用固定的回调源。
3. Cookie 写请求必须提供匹配回调源的 Origin 和 `X-CRM-Request: 1`。401 时客户端合并同一页面的并发刷新，调用 `POST /api/v1/sso/refresh`，成功后只重试一次。403 或 503 不重放。退出调用 `POST /api/v1/sso/logout`，scope 查询参数默认 client，application 结束该用户全部 CRM 绑定，central 结束当前中心会话和其关联的应用会话。客户端退出后身份中心仍可能免密签票。
4. [Flutter 原生端](../../frontend/flutter_application/README.md) 用独立公开客户端在系统浏览器登录，调用业务 API 时发送 `Authorization: Bearer <应用访问令牌>`。显式 Authorization 优先，错误时不会退回 Cookie。
5. `GET /api/v1/crm/me` 返回 userID、displayName、application、clientID、authzVersion、permissions。版本来自会话校验，权限列表包含 IAM 应用清单以及满足全局范围的 CRM 运维动作（如 `crm.tasks#read`）。清单用于界面展示，所有操作仍会实时鉴权。

各请求以 `sessions/validate` 的用户 ID 询问 `authz/policy`。拒绝降级、受限、凭据过期的会话。服务单次调用预算 2 秒。CRM 不缓存授权或单独维护本地登录，会话撤销在下次请求即时生效。主责和协作候选、导入、提醒、通信及自动化执行人通过 `users/get` 和 `users/permissions` 核对账号与应用资格。明确停用或失去资格可由主管发起释放，响应不完整或服务不可用时停止操作。

各阶段的业务授权见[目录与导入](phase1.md)、[关系](phase2.md)、[销售](phase3.md)、[商务](phase4.md)、[情报](phase5.md)、[助手](phase6.md)、[通信与规则](phase7.md)。

| IAM 资源 | 动作 | 数据范围和约束 |
| --- | --- | --- |
| crm.responsibility | read | self、org、org_tree 或 all |
| crm.responsibility | manage | org、org_tree 或 all，转出和目标部门均须在范围内 |
| crm.responsibility | accept | 仅指定接收人，且在其授权范围内 |
| crm.responsibility | audit | org、org_tree 或 all，同时检查当前部门与历史快照部门 |
| crm.events | read | 实例级操作要求 all |
| crm.tasks | read、manage | 实例级操作要求 all，写入使用 manage |

所有 manage 动作暂定要求同网、凭据未过期且 5 分钟内完成强认证。未授予数据范围时拒绝。主责列表要求 `id,resourceType,resourceID,orgID,ownerID,createdBy,status,version`，审计要求 `version,action,orgID,ownerID,actorID,requestID,createdAt`。每个所需字段都应配置 allow，缺失、拒绝或需脱敏时不返回该页。运维接口只对拥有相应全局权限的用户开放。

## 交接演练

以下路径相对 `/api/v1/crm`。写操作传 JSON，所有请求使用上述 CRM 应用会话。分页参数为 `page`、`pageSize`，默认 1 和 20，上限 10000 和 100。完整字段见 [Swagger](../swagger/swagger.json)。

| 步骤 | 请求 | 预期 |
| --- | --- | --- |
| 验证会话 | GET /me | 返回 userID，退出或停用后原访问令牌返回 401 |
| 登记 | POST /responsibilities | 提交 resourceType、resourceID、orgID、ownerID，返回主责记录 id，版本 1 |
| 盘点甲 | GET /responsibilities?ownerID=甲的UUID | 只返回可见记录及相应总数 |
| 甲停用后由主管释放 | POST /responsibilities/release-inactive | 提交 ownerID，范围内已分配和待接收项转 unassigned，重复执行返回 count 为 0 |
| 核对待分配池 | GET /responsibilities?status=unassigned | ownerID 为空，使用最新版本 |
| 指定乙 | POST /responsibilities/{id}/transfer | 提交 version、orgID、ownerID，转 pending，乙可查待接收项 |
| 乙回执 | POST /responsibilities/{id}/accept | 提交 version，转 assigned。并发接收只有一次成功 |
| 对账 | GET /responsibilities/{id}/history | 版本倒序，保留初始登记人、原负责人和每次操作人 |

对象类型为 `customer`、`opportunity`、`contract`、`task`、`cooperation`。业务接口会自动登记。单独登记用于已有对象或合成演练，仅保存引用。每个类型和资源 ID 只有一条主责。可直接指定新接收人，待接收项允许再次转交。管理操作以最新版本为准。跨部门交接需要同时具备两侧权限，单部门主管只会释放所辖记录，其他部门仍须各自盘点。

主管释放时，授权组织内的未结线索回到 open，清空本轮评估并保留历史。协作授权同步清除。处理中的导入暂停并更换运行标识，以阻止旧工作进程继续提交。由停用人执行的活动规则转 paused，重新启用须重新模拟、审批和激活。草稿、排队及明确失败的待发通信转 cancelled，结果未知的保留对账。以上和主责变更共用事务。count 仅计主责数量。恢复帐号后，原批次可显式续跑，通信和规则不会自动恢复。

401 表示缺失或失效的会话，403 表示授权不足、受限会话或需强认证（13002）。不可见审计统一返回 404。重复登记、旧版本、非本人接收和不匹配的写条件返回 409。负责人状态不符返回 412。IAM 不可用或降级返回 503（13001），不得按停用处理。成功的主责变更与审计同事务提交，失败请求按 X-Request-ID 对照访问日志。

## 验证与限制

- `./scripts/test-backend.sh` 覆盖装配、访问控制及 IAM 协议。使用一次性 PostgreSQL 库设置 `IAM_TEST_DSN` 后运行 `./scripts/test-backend.sh --with-db --race`，验证迁移重放、范围、并发、作者与事务回滚。
- `./scripts/test-iam.sh` 默认只读构建相邻的 `../hxiam`（可设置 HXIAM_DIR），使用本机已有的 Docker postgres:latest、独立临时目录和合成账号。覆盖拒绝中心令牌、签票兑换、真实策略范围、续期与退出撤销。实际环境的强认证与部门变更仍需验收。现有服务资料接口只提供激活状态及显示身份，不能证明用户与部门的隶属关系。orgID 表示授权管理员指定的业务归属。
- 暂无 IAM 停用事件推送，主管发起释放。用户状态与 CRM 分属两套事务，操作期间的状态变化需再次盘点。客户、商机、任务、未结合约和协作撤销的联合演练见[后端核查](../app/backend-audit.md)。
- 正向迁移由启动和独立迁移命令共用。回退脚本只允许空表，已有数据时应保留主责和审计记录，先备份并评估兼容性。
