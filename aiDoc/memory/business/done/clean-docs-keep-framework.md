# 清理文档，保持框架

## 做什么

清理来源仓库留下的审查、整改、版权和身份业务文档，只保留脚手架框架说明。

## 影响范围

- `docs/` 分层文档、评审清单、导航和 Swagger 产物
- `deploy/` 部署说明与 Compose 配置样本
- `aiDoc/` 中残留的身份实现描述

## 已确认约束

- 人类文档只保留框架：架构规范、分层职责、Catalog / 事件 / 任务切片
- 删除来源仓库的 `docs/audit/`、`docs/remediation/`、`docs/copyright/` 和身份业务说明
- 历史 Swagger 快照留在 `docs/_archive/`
- Swagger 产物走 `make swagger` 重新生成，不手工编辑

## 状态

已完成。
