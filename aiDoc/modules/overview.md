# 总览（AIDOC §1 目标与原则 / §2 项目目录 / §22 最终总结）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 1. 目标与原则

项目采用模块化、接口驱动、显式依赖注入的分层架构。以职责明确、依赖单向、业务与协议隔离、统一资源访问、按需抽象、可测试及可维护为目标。

本文用于新功能开发、代码生成、代码审查、项目迁移及重构。未经明确授权，不得改变既定架构或新增没有实际职责的架构层。

核心调用体系为 Controller → Usecase → Repo。Domain 提供共享数据与错误契约，Pkg 提供独立通用能力，App 负责装配和生命周期，不是业务调用的中间层。

## 2. 项目目录

```text
project/
├── aiDoc/AIDOC.md
├── config/
├── cmd/
│   ├── app/main.go
│   └── migrate/main.go
├── pkg/
└── internal/
    ├── app/
    │   └── migrates/
    ├── controller/
    │   ├── console/
    │   ├── grpc/
    │   └── restapi/
    │       ├── middleware/
    │       └── v1/
    │           ├── public/
    │           ├── authenticated/
    │           ├── authorized/
    │           ├── sensitive/
    │           ├── request/
    │           └── response/
    ├── domain/
    │   ├── entity/
    │   ├── spec/
    │   └── ecode/
    ├── repo/
    │   ├── state/
    │   ├── persistent/
    │   │   ├── store/
    │   │   ├── memory/
    │   │   ├── reader/
    │   │   ├── writer/
    │   │   └── tx/
    │   └── webapi/
    └── usecase/
        ├── service/
        ├── support/
        ├── events/
        │   ├── payloads/
        │   ├── handles/
        │   └── eventbus/
        └── scheduler/
```

Repo、Usecase 主包同时包含接口及构造函数文件；Support 主包允许定义公共能力接口。Service、Support 等实现允许按实际业务组织子包。目录树描述职责，不要求空包、空文件或每个实体都采用全部实现子包。

## 22. 最终总结

- Controller 通过 REST、gRPC 和控制台三个并列的协议入口调用同一套 Usecase 主包接口。
- Usecase：统一对外业务及能力入口。
- Service：主动业务流程。
- Support：组合内部资源与独立能力，管理运行时。
- Events：事件驱动执行，Handles 在一次消费内完成处理。
- Scheduler：时间驱动执行与任务注册。
- Repo：统一资源访问、事务及按需缓存。
- Domain：共享实体、规格和错误契约。
- Pkg：独立通用能力及基础设施。
- App：统一装配与生命周期。

以明确职责、单向依赖和按需抽象为核心，不因形式统一而增加无实际价值的架构层。本文件是设计规范，不代表现有代码已经符合全部要求或通过运行验证。
