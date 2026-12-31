// Package scheduler 是时间驱动执行体系（AIDOC §15）。
//
// 分工：
//   - 领域服务和 Support 提供任务方法，不在这里编排业务流程
//   - App 通过 MethodContributor 注册用例 Task() 返回的函数，内置方法单独标记
//   - 前端 Web：通过 TaskUseCase 配置公开方法或 HTTP 调用
//   - Engine：触发、启停、超时、重试和运行统计；不反向依赖具体业务包
package scheduler
