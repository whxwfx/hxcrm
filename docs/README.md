# docs/ 文档导航

本目录是人类文档与设计记录层。AI 协作规则在 `AGENT.MD` 与 `aiDoc/`。

## 权威文档

- [`system_design.md`](./system_design.md)：脚手架架构权威文档
- 开发规范真源：[`aiDoc/AIDOC.md`](../aiDoc/AIDOC.md)

## 架构规范（`architecture/`）

- [`architecture/01-event-driven-spec.md`](./architecture/01-event-driven-spec.md)
- [`architecture/02-coding-standards.md`](./architecture/02-coding-standards.md)
- [`architecture/03-repo-spec.md`](./architecture/03-repo-spec.md)
- [`architecture/05-contract-naming-spec.md`](./architecture/05-contract-naming-spec.md)

## 分层文档

- [`docs/controller/README.md`](./controller/README.md)
- [`docs/usecase/README.md`](./usecase/README.md)
- [`docs/repo/README.md`](./repo/README.md)
- [`docs/app/README.md`](./app/README.md)
- [`docs/config/README.md`](./config/README.md)
- [`docs/pkg/README.md`](./pkg/README.md)

## 接口产物

- 当前 Swagger：[`swagger/`](./swagger/)
- 历史快照：[`_archive/`](./_archive/)，不是当前 API 真源

## 当前切片

- [M01–M18 后端核查与验收矩阵](app/backend-audit.md)
- [M01 身份与协作](controller/crm.md)
- [M13 情报与订阅](controller/phase5.md) · [后端测试记录](app/phase5-tests.md)
- [M15 AI 助手](controller/phase6.md) · [后端测试记录](app/phase6-tests.md)
- [M16 通信中心与 M17 规则自动化](controller/phase7.md) · [后端测试记录](app/phase7-tests.md)
- [M10–M12、M18 合同、合作、指标与市场地图](controller/phase4.md) · [后端测试记录](app/phase4-tests.md)
- [M06–M09、M14 销售闭环与工作台](controller/phase3.md) · [后端测试记录](app/phase3-tests.md)
- [M05 品牌与关系](controller/phase2.md) · [后端测试记录](app/phase2-tests.md)
- [M02–M04 名单与资源目录](controller/phase1.md) · [后端测试记录](app/phase1-tests.md)
- Catalog 示例
- 事件管理
- 任务 / 调度
- Flutter 用户端：`frontend/flutter_application`，接入说明见该目录 README

当前接口以代码中的 swag 注释与 `controller` 路由为准。
