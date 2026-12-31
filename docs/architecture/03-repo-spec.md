# Repo 层专项规范

## 1. Repo 层定位

- 在 `internal/repo/` 根包按领域分文件存放，单文件过长时再拆分。按调用方需要定义小接口。同一实体可有多个接口，禁止嵌入拼成总接口
- 接口名描述资源与操作，如 `UserReader`、`UserStatusWriter`。方法名描述数据动作及条件，如 `GetByID`、`List`、`UpdateStatus`。禁止使用 `Login`、`ApproveOrder` 等业务流程名
- UseCase 负责业务决策，分别依赖所需接口。Repo 负责数据访问和一致性，多表原子操作也按实际读写命名

## 2. Repo 结构分层

```mermaid
flowchart LR
    UC[UseCase] --> C[repo 根包契约]
    C --> S[persistent/store]
    S -->|GORM| DB[(DB)]
    S -.-> R[reader]
    S -.-> W[writer]
    S -.-> TX[tx]
    C --> WA[webapi]
    C --> ST[state]
    C --> CA[persistent/cached]
    CA -->|回源接口| S
    CA -->|快照读写| State
    R --> DB
    W --> DB
    TX --> DB
    WA --> Ext[External API]
    ST --> State[(Redis / Memory)]
```

- `persistent/store`：默认一个职责用一个结构体直接操作 GORM。虚线表示按需组合，仅在有独立职责时拆出组件，禁止用一个 Store 集中实现全部仓储接口
- `persistent/reader` / `writer`：按需拆分读写
- `persistent/tx`：写路径、事务封装、提交后缓存失效
- `state`：短时状态读写
- `webapi`：外部 API 访问仓储化

## 3. 读写路径规范

- 常规增删改查、关联、分页、批量操作和事务优先使用 GORM 模型、链式 API 和 Clause。避免用 `Raw`、`Exec` 或大段 SQL 字符串实现普通操作
- ORM 难以表达的数据库特性或经验证的性能瓶颈可局部使用手写 SQL。说明原因，绑定参数，禁止拼接用户输入。建表迁移脚本按迁移规范维护
- 所有落库结构体（含关联表、审计记录）必须定义在 `internal/domain/entity`。签名优先用实体与基础类型，通用查询和结果复用 `spec`
- 落地读缓存时由独立的 cached 包处理读取与回源
- 需要事务的写操作经统一事务封装，缓存失效在提交后触发
- `UpdateMap` 仅用于非核心字段局部更新

## 4. 禁止项

- 禁止依赖 `internal/usecase`、`internal/controller`
- 禁止发布业务事件
- 禁止实现业务规则
- 禁止返回 GORM 连接、查询对象或无约束 `map` 作为主输出

## 5. 新增 Repo 落地流程

1. 在 `internal/repo/` 根包增加接口定义
2. 持久化先在 `entity` 定义或复用模型，再实现独立 Store，按需拆分内部组件
3. 若为外部 API 或短时状态，落在 `webapi` / `state`
4. 更新 `docs/repo/` 对应切片文档与 checklist
5. 在 `internal/app` 完成注入

更细的分层约定以 `aiDoc/AIDOC.md` 为准。
