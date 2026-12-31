# Domain（AIDOC §9）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 9. Domain

Domain 是 Controller、Usecase、Repo 共享的内部数据及错误契约体系，仅由 Entity、Spec、Ecode 三个子包构成，不是传统 DDD 中额外的业务执行层。不反向依赖 Controller、Usecase、Repo 或 App。

### 9.1 Entity

所有落库结构体必须定义在 `internal/domain/entity`，包括关联表和审计记录。Entity 直接用作 GORM 模型，禁止在 Repo、Usecase 或 Spec 另建持久化结构体。全项目禁止类型别名（`type X = Y`），直接使用类型声明处的名字。按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。允许字段、GORM 标签、主键、索引、约束、关联、TableName、状态常量和实体自身的简单行为。

Entity 禁止定义 JSON 标签，不承担 HTTP 参数绑定职责，不负责数据库访问、缓存访问、外部 API 调用及业务流程编排。

### 9.2 Spec

Spec 是内部共享规格与数据契约，不是单纯 DTO 包。用于非持久化数据结构、内部输入输出、查询过滤、分页、批量处理、数据范围、聚合投影、统计、配置及运行时视图。按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。

业务输入通常使用 `Input`，内部结果通常使用 `View`；其他结构按语义使用 Query、Filter、Result、Scope、Config、Status、Health、Stats 等名称。简单方法必须使用 Entity 和基础类型。通用结构统一放在 `internal/domain/spec`，列表复用 `ListResult[T]`，分页复用 `PageQuery` 和内嵌列表结果的 `Result[T]`，禁止各模块重复定义同形协议。

允许定义与规格自身相关的行为：Validate、Sanitize、默认值、分页计算、GetHash、Clone、String、构造函数、泛型结果、相关常量及规格错误等。

典型规格：PageQuery、ListResult[T]、Result[T]、BatchResultView。

允许 JSON、Form、Binding、Validate、time_format 等标签；禁止 GORM 标签，不作为独立持久化模型。Spec 不直接作为外部响应。

数据范围等查询约束由 Usecase 或授权能力计算，Repo 执行。缓存键必须区分实际影响查询结果的数据范围。禁止将客户端任意 SQL 作为可信授权条件。Spec 可以表达范围、校验结构，但不执行授权决策、数据库访问或业务流程。

### 9.3 Ecode

`package ecode` 统一定义全局错误。每条错误都有类别 Kind、登记过的稳定原因 Reason，以及由登记表分配的数字码、HTTP 状态和中英文案。

类别是 `invalid_argument`、`conflict`、`not_found`、`forbidden`、`rate_limited`、`unauthenticated`、`failed_precondition`、`internal`。传输层只按类别映射协议状态。调用方使用 `E`、`New`、`Wrap`、`WrapCode`、`WrapReason` 创建错误，用 `CodeOf`、`KindOf`、`IsKind` 判断，用 `MetaOf`、`ClientText` 取对外文案。具体签名以实现为准。错误码和原因都应稳定且唯一，支持 `errors.Is` / `errors.As`。

Repo 返回资源错误，必要时转为标准错误；Usecase 根据业务语义包装或转换；Controller 提取错误码、状态及安全消息并输出协议响应。保留底层原因用于诊断，禁止泄漏数据库细节、内部路径、密钥等。Ecode 不直接输出 HTTP/gRPC 响应或实际写日志。
