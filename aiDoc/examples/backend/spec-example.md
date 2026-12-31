# Spec 契约示例（domain/spec）

> 文件名和业务行为按目标版本源码核对。依赖约定见 [AIDOC](../../AIDOC.md)。

讲解跨接口层（controller）、用例层（usecase）、仓库层（repo）的输入/输出契约怎么写。真实样例：`internal/domain/spec/catalog.go`、`spec/task.go`、`spec/general.go`。契约按领域分文件存放，单文件过长时再拆分。

简单入参和结果优先使用基础类型与实体。以下约定适用于确需共享的非持久化结构。

## 要点

1. **后缀表意图，禁止 `Spec` 后缀**（禁止 `spec.UserSpec`）：
   - 写操作入参 `XxxInput`：创建、更新、删除等状态变更
   - 读操作条件 `XxxQuery` / `XxxFilter`：查询、列表检索，可直接透传给 repo 动态构建查询
   - 复杂输出 `XxxView`：多表聚合、字段脱敏、嵌套组合；简单单表操作直接返回 entity
2. **校验 tag 写在 spec 上**：`binding` tag（`required,min=3,max=64`）定义在这里，controller 的 request 映射后由 gin 绑定校验，不重复写两份。禁止用类型别名把 request 指到 spec
3. **服务端写入字段要注释声明**：IP、UserAgent 这类由控制层写入、不接受客户端传值的字段，在结构体注释中明确
4. **分页统一走 `spec.Result[T]`**：不另造分页形状

## 真实示例

```go
// internal/domain/spec/catalog.go
type CatalogEntryQuery struct {
    ID string
}

type CatalogEntryView struct {
    ID    string
    Title string
}
```

```go
// internal/controller/restapi/v1/request/catalog.go
type CatalogEntryQuery struct {
    ID string `form:"id" json:"id"`
}
```

Handler 将请求字段显式映射为 `spec.CatalogEntryQuery`。`spec` 的 JSON 标签不代表字段可公开，响应字段由 Response DTO 明确选择。

## 分页结果

```go
// internal/domain/spec/general.go
type ListResult[T any] struct {
    Items []T   `json:"items"`
    Total int64 `json:"total"`
}

type Result[T any] struct {
    *ListResult[T]
    Page      int  `json:"page"`
    PageSize  int  `json:"pageSize"`
    IsHasMore bool `json:"isHasMore"`
    IsHasPrev bool `json:"isHasPrev"`
}
```

仓储分页查询返回 `ListResult[T]`，用例通过 `spec.Paginate` 附加分页信息。控制层映射 DTO 时保留总数和翻页标志。对照 [分页定义](../../../internal/domain/spec/general.go) 与 [前后端契约](../../frontend-backend/boundary.md) 验证字段。

## 数据流转（spec 在文件夹协作中的位置）

- 写链路：Handler 绑定 `request/` DTO → 映射为 `spec.XxxInput` → UseCase 转 entity 执行业务规则 → Repository 持久化
- 读链路：Handler 解析参数 → 转 `spec.XxxQuery`/`Filter` → UseCase & Repo 查出 entity → UseCase 投影为 `spec.XxxView` 返回
- 分页链路：Repo 返回 `spec.Result[entity.Xxx]` → UseCase 处理结果 → controller 用 `response.MapResult` 映射成 `ListPage` DTO 输出

## 新增 spec 的检查清单

- [ ] 后缀是否匹配操作意图（Input / Query / Filter / View）
- [ ] 放对域文件（`catalog.go`、`task.go`、`events.go`…；单文件过长时按子职责拆分）
- [ ] binding tag 只写一份，request 不重复，也不用类型别名转发
- [ ] 复杂输出才建 View，简单单表直接返回 entity
- [ ] 跨栈字段变更已同步 `aiDoc/frontend-backend/`
