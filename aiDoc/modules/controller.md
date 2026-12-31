# Controller（AIDOC §8）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 8. Controller

Controller 是外部协议接入层。负责请求解析、结构校验、上下文处理、内部契约转换、调用 Usecase、输出协议响应及错误转换，不负责具体业务规则。

### 8.1 REST API、gRPC 与控制台

`restapi/` 组织 Gin 路由、中间件和版本。`restapi/v1` 按访问级别注入 API，对外挂在 `/api/v1`。gRPC 与控制台仅预留。

各协议独立实现命令或处理方法、参数绑定、DTO 和输出。即使调用同一个用例，`console`、`restapi`、`grpc` 也禁止相互引用。不要通过 `controller/common` 转发，业务复用放在用例层。

当前只装配 HTTP 与后台任务。gRPC 保留协议目录。App 注入用例并组装 V1。

App 注入用例和配置，管理共享资源和启停。业务校验、状态变更及审计编排由 Usecase 完成。

### 8.2 V1 API 分包与用例注入

`restapi/v1/` 按接口访问安全要求划分四个业务 API 实现包，而不是按业务领域划分顶层实现包。Request 与 Response 仍作为共享协议数据结构包保留。

```text
v1/
├── public/          # 公开接口
├── authenticated/   # 认证接口
├── authorized/      # 权限接口
├── sensitive/       # 敏感操作接口
├── request/
└── response/
```

| 实现包 | 访问要求 | 示例 |
|---|---|---|
| `public` | 不要求已登录身份；仍按需执行限流等公共安全措施 | 登录、注册、公开信息 |
| `authenticated` | 必须通过身份认证 | 个人资料、本人会话查询 |
| `authorized` | 身份认证及对应权限检查 | 后台用户管理、角色管理 |
| `sensitive` | 在身份认证及适用的权限检查基础上，执行对应敏感操作安全校验 | 修改密码、关键授权变更 |

四个实现包按路由所需的安全级别归类；敏感操作所需的权限、二次认证或其他安全校验按具体操作确定，不因进入敏感操作包而省略原有权限检查。包划分不代替实际中间件与业务授权。具体路由路径、二次认证机制及中间件组合按实现需求确定。

每个 Handler 按职责独立实现，构造函数只声明该处理器使用的 Usecase 主包小接口，由 App 分别注入。禁止按访问级别建总接口、总 Handler 或共享全量依赖。需要多种能力时分别传入，禁止嵌入拼成大接口。例如资料查询处理器只注入资料查询用例，会话列表处理器只注入会话查询用例。

Controller 的组合仅限于协议接入所需的接口调用和结果转换；具有业务规则、原子性要求或完整业务流程的组合操作仍由 Usecase 实现，不转移至 Controller。四个实现包不相互调用 Handler，也不绕过 Usecase 访问 Repo 或内部实现。

### IAM 授权

浏览器登录入口见 `v1/public/sso.go`，回调校验 state 和 PKCE 后使用同源 Cookie。原生端使用应用 Bearer，两者复用实时授权链。

`/api/v1` 按访问级别挂载。Catalog 在 `public`。事件和任务挂在 `authorized`。受保护组使用 `middleware.Require` 或 `middleware.Operations` 调用授权用例。由服务端构造 `spec.AccessScope`，敏感管理操作需近期强认证。资源目录、导入和个人联系方式使用独立 IAM 对象，权限绑定见 `internal/controller/restapi/v1/resources.go`。

### 8.3 Middleware

负责身份认证、API 权限检查、限流、签名校验、IP 检查、请求追踪、异常恢复及操作记录等控制层行为。需要业务能力时通过 Usecase 主包接口调用。

挂载字段过滤时显式指定响应中的记录路径，详情通常为 `data`，分页通常为 `data.items`。记录路径不匹配或规则解析失败时禁止输出未过滤内容。行范围由用例解析并交给仓储约束查询和计数。

### 8.4 Request 与 Response

Request 定义外部参数及协议绑定；Response 定义外部字段、序列化结构、字段筛选和敏感信息隐藏。Controller 将外部请求转换为 Entity、Spec 或基础类型，再调用 Usecase；将返回结果转换为明确的外部响应。

不得直接将 Entity 或 Spec 序列化作为外部响应。Entity 没有 JSON 标签并不意味着其导出字段不会被序列化，必须明确控制输出字段。

### 8.5 访问与事件发布

Controller 统一依赖 Usecase 主包接口，可以使用 Domain 和 Pkg，不直接依赖 Repo、Service、Support、Events 或 Scheduler 的内部实现。

Controller Handler 和 Middleware 可以发布操作记录、访问记录、安全记录、限流记录等控制层事件，但必须通过 Usecase 主包提供的事件发布接口，不直接使用 Events Publisher、EventBus 或底层 MQ。普通程序日志可以直接通过 Pkg 日志能力记录。

关系路由通过 IAM 动作中间件后记录鉴权用户和处理结果。关系响应显式映射可见节点、方向与证据，访问日志不记录证据正文。

销售路由按动作接入授权，区分业务版本和主责版本。活动响应按可见关联裁剪，附件正文单独鉴权。收件箱和工作台不接受替换登录人。

商务写入同时校验动作与读取权限。聚合查询要求组织级来源授权，导出在同一数据范围上增加独立动作校验。

情报的发布权限与读取权限取交集。站内通知只返回本人记录，关联业务对象经独立接口按当前数据范围读取。

助手只接收目标标识和工具名。源模块独立授权，响应显式投影可见证据。外部推理结果不能直接作为业务命令。

通信和自动化使用独立授权资源。用户身份来自会话，录音、回放、转写和导出分别授权。外发请求只接受资源编号，目标地址从受限的联系许可读取。

受保护路由的 Swagger 契约与 Gin 挂载应双向校验，授权失败须在绑定业务参数前返回。示例见 `internal/app/backend_routes_test.go`。
