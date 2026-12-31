# 前后端契约

本文记录前后端共用的响应协议，以及字段、分页和 DTO 契约。具体路由和业务字段以目标版本的路由注册、DTO、Swagger 和接口测试为准。

## 请求关联

客户端可传 `X-Request-ID`，长度为 8 到 64 个字符，允许英文字母、数字、点、连字符和下划线。缺失或格式无效时由服务端生成 UUID。以响应头 `X-Request-ID` 为准。

## 统一响应结构

业务接口采用统一 HTTP 响应结构，由 `internal/controller/restapi/v1/response` 承载。

```json
{
  "code": 200,
  "message": "ok",
  "data": {}
}
```

- `code`: 业务码，`200` 表示成功
- `message`: 提示文案
- `data`: 业务数据，无数据时省略
- HTTP 状态码与业务码独立

## 统一分页结构

分页结果为 `spec.Result[T]`：

```json
{
  "items": [],
  "total": 0,
  "page": 1,
  "pageSize": 20,
  "isHasMore": false,
  "isHasPrev": false
}
```

前后端字段名和数据类型保持一致，以 Go 结构体的 json tag 为准。

## 脚手架示例

- `GET /api/v1/catalog-entry?id=entry-1` 返回已发布目录条目 `{ id, title }`
- `GET /api/v1/events/health`、`GET /api/v1/events/stats` 返回事件中心状态，挂在 `authorized` 分组
- 任务接口挂在 `/api/v1/tasks`，挂在 `authorized` 分组

## 访问凭据

浏览器通过 CRM 同源 SSO 获取 HttpOnly 应用 Cookie，写请求附 `X-CRM-Request: 1` 和匹配的 Origin。原生端只发送 IAM 颁发给 CRM 应用的 Bearer 令牌。权限清单只用于展示。客户端不传操作者、角色或数据范围。401 需恢复 IAM 会话，403 检查权限或强认证，409 重新查询版本，503 等待服务恢复。服务凭据只能保存在后端。具体契约见 [接入说明](../../docs/controller/crm.md)。

## 异步批次与期间

导入预览只生成批次标识。提交后按服务端游标和逐行结果展示进度，取消保留已提交的记录。日期字段使用 YYYY-MM-DD，采集和授权到期使用带时区的 RFC3339。人员响应不会内嵌个人联系方式，单独按用途取值。详见 [阶段 1 契约](../../docs/controller/phase1.md)。

## 关系与时点

节点以类型和 UUID 联合标识。前端遵循返回的关系方向和核实状态，截断或空路径不能解释为全局不存在关系。有效日和证据发现、系统记录时间是不同参数。[阶段 2 契约](../../docs/controller/phase2.md)

## 销售记录与站内提醒

业务更新提交 version，交接和成员变更使用主责的 assignmentVersion。部分可见会议的正文受保护。提醒已读和行动完成独立处理，打开目标必须重新鉴权。详见[阶段 3 契约](../../docs/controller/phase3.md)。

商务写入区分业务版本和主责版本。金额用整数分，统计比例使用 0 至 1 的小数，不可计算时返回 null。导出独立授权，详见[阶段 4 契约](../../docs/controller/phase4.md)。

原文修订号 revision 与复核状态版本 version 各自独立。确认影响时回传候选中的商机、主体、主责版本，冲突后重新查询。见[阶段 5 契约](../../docs/controller/phase5.md)。

助手引用按 facts 的 1 起始编号定位，首项仅标识主体。手填后使用返回的新版本单独确认。冲突时重新查询，过期或权限变化后清除旧预览。见[阶段 6 契约](../../docs/controller/phase6.md)。

通信预约重试须保留原 externalID 和时间。unknown 只能查回执。规则模拟后重新读取版本，执行记录的队列状态与外部回执分别展示。见[通信与规则契约](../../docs/controller/phase7.md)。

关联原始行时需有来源读取权。effective 凭证传生效合同编号。停用释放返回的 count 只统计主责，其他受影响的列表需重查。见[跨模块核查](../../docs/app/backend-audit.md)。
