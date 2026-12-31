# Config 层文档索引

描述 `config` 包的加载机制、结构与评审规范。

## 文档清单

- [`checklist.md`](./checklist.md)：Config 评审清单

## 核心入口

| 文件 | 职责 |
| --- | --- |
| `loader.go` | 主加载流程（`config.env` / 默认值 / 环境变量 / flags） |
| `config.go` | `Config` 聚合结构与 Getter |
| `data/` | 配置文件（`config.env`） |
| `release.go` | 发布模式的额外校验 |

## 当前配置段

`Config` 按组件覆盖：`server`、`database`、`cache`、`mq`、`eventbus`、`logger`、`metrics`、`docs`、`iam`。

`IAM_APPLICATION`、`IAM_AUDIENCE`、`IAM_BASE_URL`、`IAM_SERVICE_ID`、`IAM_SERVICE_SECRET` 一起设置。可用 `IAM_TOKEN_ISSUER` 启用验签。Web 另配 `IAM_LOGIN_URL`、`IAM_CLIENT_ID`、`IAM_CLIENT_SECRET`、`IAM_REDIRECT_URI`。留空时受保护接口不放行，配置步骤见 [IAM 接入](../controller/crm.md)。

`docs.enabled`（`DOCS_ENABLED`）控制是否挂载内置接口文档。默认关闭。打开后访问 `/swagger/index.html`。

`cache.db`（`CACHE_DB`）选择 Redis 库编号，默认 0。`cache.enabled` 只能是 `memory` 或 `redis`。

`mq.url` 为空或 `memory` 时使用进程内队列。写成 RabbitMQ 但在 `MQ_CONNECT_TIMEOUT` 内连不上时，启动失败。

`eventbus.type` 与 `eventbus.max_event_queue_size` 已不再选择实现。设置了非空或非 0 会拒绝启动，避免旧环境变量被静默忽略。传输只看 `mq.url`。

`release` 模式禁止 `database.debug_sql_enabled`，并拒绝示例口令。`metrics.addr` 监听非回环地址时必须配置 `metrics.token`。

## 使用规范

- 新增配置项必须写入对应组件结构体并有调用方
- 无调用方的字段不要留在配置里
- `database.dsn` 必填，且必须是 PostgreSQL URL 或 libpq 关键字串。`database.driver` 只能为空或 `postgres`。`database.host`、`port`、`user`、`password`、`database` 不参与连接
- `logger.level` 只能是 zap 的级别名（`debug`、`info`、`warn`、`error`、`dpanic`、`panic`、`fatal`）。`logger.encoding` 只能是 `json`、`console` 或 `text`
- 键名按组件路径命名，例如 `server.port` → `SERVER_PORT`
- 配置在进程启动时读取一次，不监听文件变化
- `config/data` 使用 `KEY=VALUE`，不使用 YAML。键名由结构路径把 `.` 换成 `_` 并大写
- 已存在的环境变量优先于 `config.env`
- `--port` 可覆盖监听端口

## HXGoAI 可选配置

六项均留空时保留[助手的人工路径](../controller/phase6.md)。启用时同时设置以下环境变量，启动时验证。密钥从部署环境注入。

| 变量 | 约束 |
| --- | --- |
| HXGOAI_BASE_URL | HTTPS 服务根地址，禁止路径、用户信息、查询和片段。适配器追加 `/v1/chat/completions` |
| HXGOAI_API_KEY | 推理服务 Bearer 密钥，不含空白 |
| HXGOAI_MODEL | 已授权的模型别名，最长 120 字节 |
| HXGOAI_TIMEOUT | 大于零且不超过 60s 的 Go 时长，须给网关和 CRM 写入留出时间 |
| HXGOAI_MICROS_PER_K | 每千令牌的人民币微元单价，取 1 至 1000000000 的整数 |
| HXGOAI_MAX_MICROS | 单次推理预算，正整数微元 |

请求前按输入字节数、封装余量和输出上限预估。响应按服务方总令牌数核算。任一检查超额均转手填。最终扣费以 HXGoAI 侧账单和限额为准。

## 通信渠道与录音

默认关闭外发和录音采集。通信网关是本项目定义的试点适配协议，实际渠道需核验官方能力、幂等支持、费用、授权、留存和数据清除流程。使用前应在测试环境完成对账，并在网关设置实际预算。不要在配置示例中写入真实密钥。

| 变量 | 用途 |
| --- | --- |
| CHANNEL_BASE_URL | 受信 HTTPS 根地址，不带路径、查询、用户或片段 |
| CHANNEL_API_KEY | 通过环境变量注入的网关 Bearer 密钥 |
| CHANNEL_ACCOUNT | 已核验的固定渠道账号 |
| CHANNEL_CHANNELS | 允许的渠道，用英文逗号分隔，可选 phone、sms、email、wechat |
| CHANNEL_RETENTION_DAYS | 录音与转写独立留存选项。0 关闭采集，获批后可设 1 至 365 天 |

前四项同时配置或同时留空。录音仅接收已获许可的通话文件，转写由授权接口导入或人工补录。数据库及备份的访问控制、加密和清除期限由部署侧落实。

### 网关约定

- 发送使用 POST /deliveries，JSON 字段为 id、account、channel、destination、body。回执使用 GET /deliveries/{id}。两者均携带 Idempotency-Key，值为同一 CRM 会话 UUID。超时 8 秒，禁止重定向。
- 成功回应为 HTTP 200 且 JSON 含相同 id、state 和 receipt。sent 表示渠道确认受理，receipt 必须是非空唯一回执。只有渠道能保证未执行时才返回 failed。其他结果视为 unknown。
- 网关必须保证同一幂等键只受理一次，重复请求返回原回执。未确认该能力时保持关闭。通道重新启用前应检查原有积压及未知状态，已交付的动作无法通过本地取消撤回。
