# 领域模型示例（domain/entity）

> 文件名和业务行为按目标版本源码核对。依赖约定见 [AIDOC](../../AIDOC.md)。

所有落库结构体都定义在 `internal/domain/entity`，包括关联表和审计记录。Repo 直接使用实体。实体按领域分文件存放，单文件过长时再拆分。全项目禁止类型别名。以下节选自 [目录实体](../../../internal/domain/entity/catalog.go)。

```go
type CatalogEntry struct {
    ID        string `gorm:"primaryKey;size:64"`
    Title     string `gorm:"size:256;not null"`
    Published bool   `gorm:"not null;default:false"`
}

func (CatalogEntry) TableName() string { return "catalog_entries" }
```

实体允许使用 GORM 标签，禁止 JSON 标签。导出字段仍可被序列化，Controller 必须显式映射允许公开的字段到响应 DTO。共享查询条件和结果结构放在 `spec`。新增表或变更字段时同步检查 `migrations/`。
