# aiDoc

正文只保留三类上下文：框架、协议、契约。记忆单独放在 `memory/`。先读 [AGENT.MD](../AGENT.MD)，再按任务选择入口。项目级规则以该文件为准。

## 框架

架构与开发规范以 [AIDOC](AIDOC.md) 为唯一规范，正文按模块分散见 [modules/](modules/README.md)：

- [AIDOC — Go 项目架构与开发规范（完整版）](AIDOC.md)
- [分模块规范索引](modules/README.md)
- [开发工作流](relations/development-workflow.md)
- [分层示例](examples/backend/README.md) · [Go 依赖倒置示例](examples/backend/dependency-inversion-example.md)
- [前端示例](examples/frontend/README.md)

## 协议与契约

前后端共用的响应协议、分页、字段和 DTO 边界见 [前后端契约](frontend-backend/boundary.md)。

层间契约（UseCase、Repo、`spec`、`ecode`）见分层规则与对应示例。

## 记忆

- [记忆规则](memory/README.md)
- [长期偏好与协作方式](memory/long-term/README.md)
- [业务需求索引](memory/business/demand-index.md)

涉及实际 API、运行参数或接线文件时，以目标版本的源码、生成产物和接口测试核对。项目约定以 `docs/system_design.md` 作为完整架构的设计文档入口。
