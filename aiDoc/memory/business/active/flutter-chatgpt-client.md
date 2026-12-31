# Flutter 用户端 ChatGPT 风格页面

2026-12-29 用户要求在 `frontend/flutter_application` 按 ChatGPT 的视觉与页面布局设计用户端，并对接现有后端。

范围：登录接入（IAM Bearer 令牌）、侧栏工作台、主体/场所/人员/品牌/关系/导入/主责页面，统一响应 `{ code, message, data }` 与分页 `spec.Result[T]`。管理端 `frontend/web` 不复用。

2026-12-29 已在本机 IAM 登记受众 `hxcrm`，服务凭据写入本地 `config/data/config.env`（不入库）。CRM 监听 `127.0.0.1:8081`，经 `https://127.0.0.1:18443` 校验会话。用户仍需本人访问令牌，以及 `crm.directory`、`crm.contact`、`crm.import`、`crm.relationship`、`crm.responsibility`、`iam.profile` 的动作、范围和字段授权。

2026-12-31 用户要求页面布局改为参考结算模块，见 [Flutter 用户端按结算模块优化页面布局](flutter-settlement-layout.md)。
