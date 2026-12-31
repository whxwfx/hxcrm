# 配置示例（config/）

> 文件名和业务行为按目标版本源码核对。依赖约定见 [AIDOC](../../AIDOC.md)。

讲解配置结构与加载方式。真实样例：`config/loader.go`、`config/config.go`、`config/release.go`、`config/data/config.env`。

## 要点

1. **结构体集中在 `config.go`**：`Config` 覆盖 `server`、`database`、`cache`、`mq`、`eventbus`、`logger`、`metrics`、`docs`
2. **加载时校验**：`loader.go` 的 `config.New(path)` 读入后调用校验。发布模式的额外约束在 `release.go`
3. **启动时读取一次**：`loader.go` 的 `config.New(path)` 读取目录下的 `config.env`（`KEY=VALUE`）。不监听文件变化，已存在的环境变量优先
4. **配置文件**：
   - `config/data/config.env`：本地生效配置
   - `deploy/config.env.example`：宿主机样本
5. **不从配置注册业务对象**：定时任务和业务参数从数据库加载

## 真实示例

```go
// cmd/app/main.go —— 入口只做加载
cfg, err := config.New(configPath)
```

## 协作与契约

- `cmd/app/main.go` 加载 → `internal/app` 消费。消息队列配置由 `internal/app/mq_config.go` 的 `ConvertToMQConfig` 转成 `mq.Config`
- `deploy/docker-compose/config.lite.env.example` 与 `deploy/docker-compose/config.full.env.example` 是部署态配置样本，键名与 `config/data/config.env` 一致

## 新增配置项的检查清单

- [ ] 字段加在 `config/config.go` 的对应配置段
- [ ] `config/data/config.env` 已补对应的 `KEY=VALUE`，键名为大写并将 `.` 换成 `_`
- [ ] 敏感项走环境变量，不把密钥写进可提交的 env 样本
- [ ] 该项是否本该进数据库（渠道、任务、业务参数不在配置文件注册）
