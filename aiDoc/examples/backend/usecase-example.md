# UseCase 示例

[用户查询仓储](repo-example.md)提供按 ID 读取的能力。以下示例只展示依赖边界，省略导入。根包契约按领域分文件存放，单文件过长时再拆分。权限校验、记录缺失和错误转换按具体用例处理。

## 根包契约与构造函数

```go
// internal/usecase
type UserLookup interface {
    Lookup(ctx context.Context, id uuid.UUID) (*entity.User, error)
}

func NewUserLookup(users repo.UserReader) UserLookup {
    return service.NewUserLookup(users)
}
```

## 独立实现

```go
// internal/usecase/service
type UserLookup struct {
    users repo.UserReader
}

func NewUserLookup(users repo.UserReader) *UserLookup {
    return &UserLookup{users: users}
}

func (s *UserLookup) Lookup(ctx context.Context, id uuid.UUID) (*entity.User, error) {
    return s.users.GetByID(ctx, id)
}
```

- 修改状态的用例单独定义接口、实现与构造函数。禁止把两者合成总接口或共用大 Service。
- 简单依赖直接传参。依赖较多时仅为当前实现定义专用 Deps，逐项声明需要的小接口。
- App 分别装配。查询 Handler 只注入 `usecase.UserLookup`，显式映射可公开的响应字段。
- 实现子包不反向导入 UseCase 根包。跨服务协作使用消费方所需的小接口。
