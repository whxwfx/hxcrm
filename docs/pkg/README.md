# pkg 层文档索引

描述 `pkg` 基础设施层的模块职责与边界。当前为扁平组织，包名即目录名。

## 文档清单

- [`checklist.md`](./checklist.md)：pkg 评审清单
- [`services/`](./services/README.md)：各组件服务级文档

## 当前包

| 包 | 说明 |
| --- | --- |
| `database` | GORM 连接。应用只支持 PostgreSQL，MySQL 与 SQLite 的 DSN 会被拒绝 |
| `cache` | 内存 / Redis 缓存 |
| `mq` | RabbitMQ / 内存队列 |
| `httpserver` | Gin HTTP 服务器封装 |
| `logger` | 文件日志、事件近期记录与请求追踪 |
| `task` | 通用定时 / 调度基础设施 |
| `metrics` | 独立监听上的 Prometheus 指标 |
| `observe` | 存储层上报观察钩子，不依赖指标包 |
| `i18n` | 语言解析 |

`pkg/` 里还有若干通用工具包。新增组件须先补服务级文档。

## 使用规范

- `pkg` 只提供通用能力，不承载业务流程编排
- 禁止依赖 `internal`
- 新增组件须先补服务级文档：职责、接口、依赖、错误语义、配置项
