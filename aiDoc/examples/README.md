# 示例层

新增代码前按层查阅示例。后端先看 [可独立测试的 Go 依赖倒置示例](backend/dependency-inversion-example.md)，再通过 [分层示例索引](backend/README.md)查阅各层写法。

## backend/

- `entity-example.md`: 落库模型使用 GORM 标签，禁止 JSON 标签
- `spec-example.md`: 跨层 IO 契约（Input / Query / Filter / View、`Result[T]`）
- `ecode-example.md`: 错误码注册与 repo → usecase → controller 错误流转
- `repo-example.md`: repo 接口定义与实现放置
- `usecase-example.md`: usecase 依赖注入与业务编排
- `controller-example.md`: REST handler、DTO、统一响应与路由分组
- `events-example.md`: 事件载荷、发布与处理单元
- `app-example.md`: 组装接线、迁移与生命周期（新增业务切片的接线清单）
- `config-example.md`: 配置结构与 `config.env` 加载
- `pkg-example.md`: 基础设施轮子的零业务依赖与注入模式

## frontend/

- `service-example.md`: 服务层接入（生成 vs 手写）
- `page-example.md`: Ant Design Pro 页面组织（ProTable + access + i18n）
- `component-example.md`: 通用组件与外部 store 解耦

## 阅读顺序

写一个新功能时按链路读：`entity → spec → ecode → repo → usecase → controller → events`（如涉及），加上接线侧 `app → config`；新增技术轮子读 `pkg`。前端侧 `service → page → component`。

Flutter 用户端见 `frontend/flutter_application/`，契约仍走 `frontend-backend/boundary.md`。

各文件夹的职责总览、协作关系与契约清单见 `aiDoc/AIDOC.md`。
