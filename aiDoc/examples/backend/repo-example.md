# Repo 示例

查询用户只需 ID 和实体。查询接口放在 `internal/repo` 根包，写入操作由独立接口和实现负责。契约按领域分文件存放，单文件过长时再拆分。以下为示意代码，省略导入和项目错误包装。

```go
type UserReader interface {
    // GetByID 在记录不存在时返回 (nil, nil)。
    GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
}
```

## 单结构体 Store

`persistent/store` 平铺实现并直接使用 GORM。查询只依赖数据库连接，无需额外的 Reader、Cached 或 Tx 组件。当前仓库的 Catalog 仓储见 `internal/repo/persistent/store/catalog.go`。

```go
type UserReadStore struct {
    db *gorm.DB
}

func NewUserReadStore(db *gorm.DB) *UserReadStore {
    return &UserReadStore{db: db}
}

func (s *UserReadStore) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
    var user entity.User
    err := s.db.WithContext(ctx).Where(map[string]any{"id": id}).Take(&user).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &user, nil
}
```

## 评审要点

- App 将此实现绑定到 `repo.UserReader`。业务判断由用例负责，禁止把查询命名为 `Login`。
- 落库结构体只在 `entity` 定义。列表总数和分页复用 `spec.ListResult[T]`、`spec.Result[T]`。
- 仅在需要缓存回源、读写复用或复杂事务协调时组合内部组件。多表原子写入由 Repo 管理事务，提交后再失效缓存。
- 手写 SQL 例外及依赖方向见 [Repo 规范](../../../docs/architecture/03-repo-spec.md)。
