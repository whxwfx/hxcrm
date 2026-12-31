# 架构规范目录

本目录只保留**规范类**文档；架构总览、分层职责、当前切片与流程已收敛到权威文档 `docs/system_design.md`。开发细则真源：`aiDoc/AIDOC.md`。

## 文档索引

- [`01-event-driven-spec.md`](./01-event-driven-spec.md)：事件驱动架构规范
- [`02-coding-standards.md`](./02-coding-standards.md)：代码编写强约束
- [`03-repo-spec.md`](./03-repo-spec.md)：Repo 层专项规范
- [`05-contract-naming-spec.md`](./05-contract-naming-spec.md)：`spec` 契约命名规范

## 使用规则

- 架构机制类问题以 `docs/system_design.md` 为准
- 新增流程类内容优先更新 `system_design.md`；规范类内容按职责归档到本目录
- 不允许把跨主题内容回写为单一「大而全」文档
- 分层写法以 `aiDoc/examples/backend/` 为准
