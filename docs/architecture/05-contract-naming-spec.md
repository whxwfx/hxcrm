# 数据契约与命名规范

## 1. 选择数据类型

| 场景 | 优先使用 | 示例 |
| --- | --- | --- |
| 单值、标识、计数或判断 | 基础类型或已有标识类型 | `string`、`int64`、`bool`、`uuid.UUID` |
| 读写持久化记录 | `internal/domain/entity` | `*entity.User` |
| 共享条件、组合输入、投影、列表和分页 | `internal/domain/spec` | `spec.PageQuery`、`spec.Result[*entity.User]` |
| 外部请求与响应 | Controller 的协议 DTO | `request`、`response` |

凡是落库的结构体都必须定义在 `entity`，包括关联表和审计记录。实体允许 GORM 标签，禁止 JSON 标签。不得在 Repo 内复制表模型，也不得将 Spec 或请求 DTO 直接作为写库模型。

## 2. 接口与方法命名

Repo 接口及方法必须描述数据操作。用 `UserReader.GetByID` 表达按 ID 查询，用 `UserCreator.Create` 表达插入记录。注册涉及校验与业务决策，`Register` 属于 UseCase，禁止以 `RegistrationRepo.Register` 封装该流程。

接口按职责分别注入。签名可使用 `context.Context` 和 `error`，禁止暴露 GORM 连接、查询对象或 Redis 客户端。

## 3. 共享结构命名

简单参数或实体能表达时直接使用。确需共享的非持久化结构统一放在 `spec`，避免重复的 `Spec` 后缀。

- `Input` 表示需要组合多个字段的输入。写入前将持久化字段映射到实体。
- `Query` / `Filter` 表示查询条件。多条件检索可复用同一组过滤字段。
- `View` 表示聚合或投影结果。仅供协议展示的字段留在响应 DTO。

## 4. 通用列表与分页协议

沿用 [通用结果定义](../../internal/domain/spec/general.go)，各模块通过泛型参数指定条目类型。

- 仅需记录时返回实体切片。需要总数时用 `spec.ListResult[T]`，包含 `Items` 和 `Total`。
- 分页条件使用 `spec.PageQuery`。分页结果使用 `spec.Result[T]`，内嵌 `*ListResult[T]`，增加 `Page`、`PageSize`、`IsHasMore`、`IsHasPrev`。
- Controller 将实体或投影逐条映射到响应 DTO，保留分页信息。禁止直接序列化 Entity 或 Spec。外部字段发生变化时同步前后端契约和生成产物。
