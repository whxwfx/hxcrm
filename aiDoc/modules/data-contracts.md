# 数据及接口规范（AIDOC §17）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 17. 数据及接口规范

| 类型 | 位置 | 用途 |
|---|---|---|
| Entity | Domain/Entity | 内部实体和持久化模型 |
| Input/View/Query/Filter/Result/Scope | Domain/Spec | 内部共享数据契约 |
| Request/Response | Controller | 外部协议输入输出 |
| Payload | Events/Payloads | 事件数据 |
| 任务契约 | Scheduler | 调度定义及处理函数 |

| 类型 | GORM 标签 | JSON 标签 | 请求绑定 |
|---|---|---|---|
| Entity | 允许 | 禁止 | 不承担 |
| Spec | 禁止 | 允许 | 按需允许 |
| Request | 不使用 | 按需允许 | 允许 |
| Response | 不使用 | 按需允许 | 不承担 |
| Payload | 不承担 | 按需允许 | 不承担 |

Controller、Usecase、Repo 按职责拆分接口、实现和依赖。Repo 接口及方法按数据操作命名，业务动作由 Usecase 表达。构造函数使用 New 前缀。依赖显式传入，不在业务实现中随意构造其他业务模块；自身负责的动态运行时对象可由对应 Support 创建。全项目禁止类型别名，跨层直接使用 `entity`、`spec` 或原声明包中的类型名。
