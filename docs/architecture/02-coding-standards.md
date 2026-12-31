# 代码编写强约束

Controller、UseCase、Repo 的接口、实现和依赖都按职责拆分。禁止大接口、嵌入多个小接口拼成的总接口，以及集中承接多种职责的实现。每个 Handler、Service、Store 独立声明所需依赖。确需多个接口时分别注入，禁止共享全量依赖结构。

## 1. Controller 规范

- 只能调用 `usecase` 主包接口，不得调用 `repo.*`
- 不得 import `usecase/service`、`support`、`events`、`scheduler` 或 repo 实现子包
- 只做参数绑定、轻量校验、DTO 转换、响应封装
- 禁止写业务规则（配额、策略、状态机）
- 允许提取 Header/Context 元数据传递给 UseCase 输入

## 2. UseCase 规范

- 一个公开方法对应一个业务动作
- 接口与 `NewXxx` 在 `internal/usecase/` 根包。按领域分文件存放，单文件过长时再拆分
- 通过接口依赖 Repo / EventPublisher 等抽象
- 不依赖 `gin.Context`，统一 `context.Context`
- 事件发布在业务动作完成后执行，主流程优先保证稳定
- 实现子包不得反向依赖 usecase 主包

## 3. Repo 规范

- 接口定义在 `internal/repo/` 根包。按领域分文件存放，单文件过长时再拆分
- Repo 接口和方法按数据操作命名。签名优先使用实体与基础类型，禁止暴露 ORM 连接或查询对象
- Repo 只做数据访问与聚合，不做业务策略判断
- 读写统一经 Repo 入口，不允许在 UseCase 直连 DB
- 默认单个 Store 使用 GORM，尽量避免手写 SQL。仅按实际需要组合组件，详见 [Repo 规范](03-repo-spec.md)

## 4. Domain 规范

- `entity`：所有落库结构体必须在此定义，允许 GORM 标签，禁止 JSON 标签。按领域分文件存放，单文件过长时再拆分
- `spec`：共享的非持久化契约，统一列表和分页结果，禁止 GORM 标签；命名见 `05-contract-naming-spec.md`。按领域分文件存放，单文件过长时再拆分
- Entity/Spec 不得直接作为外部 HTTP/gRPC 响应
- 错误码在 `ecode`：源头 `E`，用例 `Wrap`/`WrapCode`，控制层 `Fail`/`HandleError`

## 5. Event 规范

- 位置：`internal/usecase/events`
- 命名统一点分风格，新增事件必须补 `constants.go`
- 事件注册集中在应用启动阶段
- Handles 不发布事件；无 Modules 层

## 6. App / Pkg

- `internal/app` 只装配与生命周期，不写业务规则
- `pkg` 零业务依赖，禁止依赖 `internal`
