# 对齐最新 aiDoc

## 做什么

参考 hxgoai 的最新框架文档，把本仓库 `aiDoc/` 对齐到当前架构规则。

## 影响范围

- `AGENT.MD` 与 `.cursor/rules/` 适配层
- `aiDoc/AIDOC.md`、`modules/`、`examples/`、`relations/`、`frontend-backend/`

## 已确认约束

- 对齐框架、协议、契约，不搬 hxgoai 的 LLM 平台业务正文和业务记忆
- 示例对照本仓库 Catalog、事件管理和任务调度源码
- 入口、迁移、禁止类型别名、GORM 实现平铺、V1 访问级别分包按最新规则书写

## 状态

已完成。
