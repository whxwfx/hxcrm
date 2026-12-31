# Pkg 示例（pkg/）

> 文件名和业务行为按目标版本源码核对。依赖约定见 [AIDOC](../../AIDOC.md)。

讲解基础设施轮子的组织标准。真实样例：`pkg/password`、`pkg/totp`、`pkg/cache`、`pkg/mq`。

## 要点

1. **零业务依赖**：pkg 不 import `internal/`；pkg 之间尽量少互相依赖
2. **不读配置、不读库**：pkg 只做纯技术能力，配置与状态由 `internal/` 注入；典型分工如 `pkg/password` 只负责哈希和策略，账号存储和校验编排在用例
3. **接口优先**：对外暴露小接口 + `NewXxx` 构造函数，能力可被 usecase 以接口形式依赖
4. **一包一能力**：不再往包里塞第二职责；运行时类能力单独立包

## 真实示例

```go
// pkg/password/hasher.go —— 只做 Argon2id 哈希，不知道账号存在哪
package password
```

- `pkg/password` 不知道登录流程是什么，不知道哈希存哪；存储在 Repo，编排在使用它的 usecase
- `pkg/totp` 只生成密钥并校验验证码，不保存密钥

## 协作与契约

- 只被 `internal/` 与 `cmd/` 依赖，方向单向
- 技术能力优先沉淀到 `pkg/` 而不是写进 `internal/` 业务代码（见 `AGENT.MD` 模块划分）
- 业务授权判定不放进 `pkg/`

## 新增 pkg 的检查清单

- [ ] 不 import `internal/`；与现有 pkg（cache/mq/logger…）不重复造轮子
- [ ] 构造函数只收显式参数，不读文件/数据库
- [ ] 对外暴露接口 + 工厂，实现细节私有
- [ ] 有独立可运行的用法（被 cmd/test 或 usecase 消费），不留"无消费方"的死代码
