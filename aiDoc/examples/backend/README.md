# backend 示例

先读 [Go 依赖倒置示例](dependency-inversion-example.md)，从一个查询走完契约、实现、组装与测试。下列分层片段说明各层写法，文件名和业务行为按目标版本源码核对。新增代码遵循 [AIDOC](../../AIDOC.md)。

按依赖链路组织：

- `entity-example.md`: `internal/domain/entity` 落库模型使用 GORM 标签，禁止 JSON 标签
- `spec-example.md`: `internal/domain/spec` 跨层 IO 契约（Input / Query / Filter / View、`Result[T]`）
- `ecode-example.md`: `internal/domain/ecode` 错误码注册与分层错误流转
- `repo-example.md`: `internal/repo` 契约在根包、GORM 实现平铺在 `persistent/store`
- `usecase-example.md`: `internal/usecase` 主包契约与构造函数，业务编排由 Service 负责
- `controller-example.md`: `internal/controller/restapi` 的 DTO、统一响应、路由分组与 Swagger
- `events-example.md`: `internal/usecase/events` 机制契约、payloads/handles/eventbus（无 Modules）
- `app-example.md`: `internal/app` 组装接线、迁移与生命周期
- `config-example.md`: `config/` 配置结构与 `config.env` 加载
- `pkg-example.md`: `pkg/` 基础设施轮子的零业务依赖与注入模式

目标目录

- `internal/domain/**`、`internal/repo/**`、`internal/usecase/**`
- `internal/controller/restapi/**`、`internal/usecase/events/**`、`internal/app/**`
- `internal/app/migrates/**`、`migrations/**`
- `config/**`、`pkg/**`

## 对照源码

请求驱动链路可对照公开 Catalog、事件管理和任务调度。迁移由服务启动和 `cmd/migrate` 共用。
