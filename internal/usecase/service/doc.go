// Package service 是主动业务执行与流程编排根包。
//
// 职责（AIDOC §12）：业务校验、状态判断、业务权限、组合 Repo 与 Support、
// 产出业务结果并经内部契约发布业务事件。
//
// 允许按领域建子包，例如 service/auth、service/authz、service/recovery、service/purge。
// 同级子包可以跨包协作，但只能依赖本主包声明的接口，不能依赖其他子包实现。
// 跨包协作接口定义在本包，由 App 注入具体实现。同一子包内部的协作接口留在该子包。
//
// 禁止：
//   - 依赖其他 Service 子包实现、Controller、Usecase 主包、Repo 实现子包
//   - 直接访问业务数据库 / Redis / 外部业务 API（须经 Repo / Support）
//
// 示例子包布局：
//
//	service/
//	├── authz/       # 授权判断与分域管理变更
//	├── partition/   # 分区维护策略与执行
//	├── auth/        # 注册、登录、凭证、设备、多因素、会话
//	├── recovery/    # 恢复、审计完整性、一致性检查
//	└── purge/       # 账号清理
package service
