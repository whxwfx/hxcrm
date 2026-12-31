# Controller 示例

每个 Handler 独立声明并注入实际使用的 UseCase 小接口。查询与管理操作分别实现，禁止共用总 Handler 或全部用例依赖。

## 任务列表

`restapi/v1/authorized/tasks.go` 挂在 `authorized` 分组。路由分组在 V1 挂载时注入 IAM 授权中间件。处理方法将查询 DTO 转成用例入参，通过 `MapResult` 映射每条记录并保留分页信息。

```go
// @Summary 分页查询任务
// @Tags tasks
// @Param page query int false "页码"
// @Param current query int false "兼容旧版页码"
// @Param pageSize query int false "每页条数，最大 100"
// @Param taskName query string false "任务名称"
// @Param enabled query bool false "启用状态"
// @Param executorType query string false "执行器类型"
// @Success 200 {object} response.Response[response.ListPage[response.ScheduledTask]]
// @Router /api/v1/tasks [get]
func (api *TasksAPI) List(c *gin.Context) {
	var q request.ScheduledTaskQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, ecode.E("TasksAPI.List", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	query, err := q.ToSpec()
	if err != nil {
		response.Fail(c, ecode.E("TasksAPI.List", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	if q.Page == 0 && q.Current != 0 {
		c.Header("Deprecation", "true")
	}
	result, err := api.Tasks.ListTasks(c.Request.Context(), query)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(result, toScheduledTask))
}
```

## 公开读取

`restapi/v1/public/catalog.go` 只注入 `usecase.CatalogUseCase`。Handler 绑定查询参数，映射为 `spec.CatalogEntryQuery`，再把 `spec.CatalogEntryView` 转成 `response.CatalogEntry`。禁止把 Entity 或 Spec 直接作为外部响应。分层规则见 [AIDOC](../../AIDOC.md)。
