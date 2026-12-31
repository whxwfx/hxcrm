# Usecase（AIDOC §11）

> 对应 [AIDOC.md](../AIDOC.md) 的同编号章节。

## 11. Usecase

Usecase 是业务执行及能力管理层，由 Service、Support、Events、Scheduler 四个平级子包组成。主包只声明面向调用方的接口和 New 构造函数。实现、依赖结构和业务规则留在各职责子包。Service 和 Support 内部使用各自定义的窄接口，App 负责装配和实例共享。

### 11.1 对外接口

按独立业务职责定义小接口和对应实现。主包按领域分组存放，一个领域一个文件；单文件过长时再按子职责拆分。禁止多个职责共用大接口、嵌入组合成总接口，或把拆开的接口集中到同一个大 Service。每个实现分别声明并注入实际所需依赖，不共享全量 Deps。

构造函数采用 NewAuth、NewSession、NewUser、NewCaptcha 等名称并返回对外接口，具体实现构造函数按实现语义命名。复杂依赖可采用 XxxDeps，简单依赖直接传参。

Service、Support、Events、Scheduler 不得反向依赖 Usecase 主包。主包可通过 Go 隐式接口直接返回实现，不为形式统一建立无意义转发层。

### 11.2 协议隔离

接口优先使用 Entity 和基础类型，按需使用 Spec、通用标准库类型、context.Context、集合、泛型结构及标准 error。禁止用类型别名转发 Spec、Entity 或子包类型。不直接依赖 Gin Context、HTTP Request、HTTP ResponseWriter、gRPC 生成的 Request/Response、Controller DTO 等传输层对象。

文件上传和流式处理优先使用 io.Reader、io.Writer 或内部 Spec；具体契约根据需要确定。Controller 负责协议转换，Usecase 负责业务校验。简单场景可以直接使用基础类型或 Entity，不强制额外 Input/View。
