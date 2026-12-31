# 错误码示例（domain/ecode）

> 文件名和业务行为按目标版本源码核对。依赖约定见 [AIDOC](../../AIDOC.md)。

讲解错误码注册与"repo → usecase → controller"错误流转契约。真实样例：`internal/domain/ecode/codes.go`、`catalog.go`、`task.go`、`errors.go`。

## 要点

1. **码值集中登记**：`codes.go` 按段分配，通用 10000、目录 11000、定时任务 12000。原因和中英文案在对应登记文件。常量命名 `ErrCodeXxx`
2. **工具函数（`errors.go` 真实签名）**：
   - `E(op, code, msg, err)`：出错点记位置、错误码与原始错误，技术失败用内部错误码，并保留 `errors.Is` 哨兵
   - `New(kind, reason)`：按类别和原因构造业务错误
   - `Wrap(op, msg, err)`：只补上下文，不改错误码
   - `WrapCode(op, code, msg, err)`：包成业务错误码
   - `CodeOf(err)`：取错误码；`MetaOf` / `ClientText`：按请求语言翻译 HTTP 状态码与中英文案
3. **分层职责**：repo 在出错点用 `E` → usecase 用 `E`/`WrapCode`/`Wrap` 定型 → controller 交给 `response.Fail`/`HandleError`，不打印

## 真实示例

```go
// internal/domain/ecode/codes.go —— 登记错误码
ErrCodeInvalidCatalogID     = 11001
ErrCodeCatalogEntryNotFound = 11002
```

```go
// internal/usecase/service/catalog.go —— usecase 侧真实用法
if id == "" {
    return spec.CatalogEntryView{}, ecode.E("GetCatalogEntry", ecode.ErrCodeInvalidCatalogID, "", nil)
}
```

```go
// internal/controller/restapi/v1/public/catalog.go —— controller 侧真实用法
view, err := api.Catalog.GetCatalogEntry(c.Request.Context(), spec.CatalogEntryQuery{ID: q.ID})
if err != nil {
    response.HandleError(c, err)
    return
}
```

## 协作与契约

- 唯一注册中心在 `domain/ecode/`；任何层不得在别处新造错误码体系
- 响应文案由 `MetaOf` / `ClientText` 按请求语言翻译，控制层不做字符串拼接
- 前端消费 `{ code, message }`：`frontend/web/src/requestErrorConfig.ts` 统一处理业务码 → 文案映射，页面不散落数字码判断
- 禁止将数据库错误、密钥或供应商原始信息拼进客户端文案

## 新增错误码的检查清单

- [ ] 码值加在 `codes.go` 对应段，原因和文案加在对应登记文件
- [ ] 常量命名 `ErrCodeXxx`，注释一句话语义
- [ ] `MetaOf` 注册表是否补了中英文案与 HTTP 状态码
- [ ] 需要 `errors.Is` 判定的场景是否保留了哨兵
- [ ] 前端对该码有明确处理路径（提示 / 跳转 / 静默）
