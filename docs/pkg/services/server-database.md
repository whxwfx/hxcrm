# server/database

## 定位

统一数据库连接构建与连接池配置，向上返回 `*gorm.DB`。

## 核心文件

- `pkg/database/database.go`
- `pkg/database/mysql.go`
- `pkg/database/postgresql.go`
- `pkg/database/option.go`
- `pkg/database/model.go`

## 关键机制

- `New(...)` 根据 DSN 识别数据库类型，并注入连接池参数（max open/idle/lifetime、空闲超时）
- 应用只支持 PostgreSQL。`config` 校验和 `internal/app/db.go` 的 `openDB` 都拒绝 MySQL 与 SQLite 的 DSN，启动直接失败，没有回退
- `pkg/database` 仍保留 MySQL 方言识别（`mysql.go`），它被 DSN 探测分支引用，但业务路径到不了它

## 配置项

- 配置来源：`config.GetDatabaseConfig`
- 关键参数：`dsn`、`driver`、`maxOpenConns`、`maxIdleConns`、`connMaxLifetime`
- 默认行为：驱动必须是 `postgres`，DSN 必须是 PostgreSQL，否则配置校验失败
- 启动影响：主库初始化失败通常阻断启动

## 初始化入口

- 装配：`internal/app/db.go` 的 `openDB` 调用 `pkg/database.New`

## 调用方

- `internal/repo/persistent/store`

## 降级与失败策略

- 初始化失败：返回错误，默认阻断应用启动
- 运行时失败：由上层仓储返回 SQL/连接错误，并由 usecase 决定重试或终止
- 外部依赖失败：数据库不可达时不自动吞错，保持显式失败

## 测试与验证

- `pkg/database` 当前没有独立 `_test.go`。连接失败由应用启动路径直接返回错误

## 边界约束

- 仅负责连接与连接池，不承担业务事务编排
- 事务由仓储使用 GORM 事务管理

## 使用边界

- 仅负责连接与配置，不负责业务事务编排
- 事务编排由上层仓储处理
