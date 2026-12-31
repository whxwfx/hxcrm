# server/cache

## 定位

统一缓存抽象，支持 Redis 与内存实现切换。

## 核心文件

- `pkg/cache/cache.go`
- `pkg/cache/redis.go`
- `pkg/cache/memory.go`

## 关键机制

- `Open(...)` 根据配置打开缓存。Redis 模式下同时返回底层客户端，供其他组件复用
- `NewStrict(...)` 根据配置选择实现。请求 Redis 但初始化失败时返回错误，不回退
- `New(...)` 仍保留失败回退内存的旧行为，应用装配使用 `Open`
- 提供 `Set/Get/Delete/Incr/SetNX/Keys/Eval` 等统一接口

## 配置项

- 配置来源：`config.GetCacheConfig`
- 关键参数：`enabled(memory|redis)`、`host`、`port`、`password`、`db`、`tls`
- 默认行为：应用装配走 `Open`，Redis 不可用则启动失败
- 启动影响：缓存初始化失败时阻断启动

## 初始化入口

- DI 装配：`internal/app/services.go` 中 `ProvideServices` / `provideCache`
- 典型链路：`ProvideServices -> pkg/cache.Open -> cache.Cache` 与共享 `*redis.Client`

## 调用方

- `internal/app` 在启动时 Ping 缓存，关停时关闭缓存

## 降级与失败策略

- 初始化失败：`Open` / `NewStrict` 返回错误，应用不回退到内存缓存
- 运行时失败：由调用方决定是否回源或失败
- 外部依赖失败：Redis 中断时由调用方处理

## 测试与验证

- `pkg/cache` 有地址、键匹配、Redis 和 TLS 测试

## 边界约束

- 仅提供通用缓存能力，不定义业务缓存键策略
- 不负责业务缓存键和事务后失效

## 使用边界

- 仅提供缓存能力，不处理业务缓存策略
- 事务一致性由仓储事务负责
