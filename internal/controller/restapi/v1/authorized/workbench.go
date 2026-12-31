package authorized

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type WorkbenchAPI struct{ UseCase usecase.Workbench }

// @Summary 汇总本人今日、逾期、待办、未读与日程
// @Tags M14 通知与工作台
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "UUID"
// @Param activityID query string false "UUID"
// @Param state query string false "state"
// @Param kind query string false "kind"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Param overdue query bool false "overdue"
// @Success 200 {object} response.Response[response.WorkbenchView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/workbench [get]
func (api *WorkbenchAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	q, ok := salesQuery(c, "businessID", "activityID", "state", "kind", "from", "until", "overdue")
	if !ok {
		return
	}
	out, err := api.UseCase.Get(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toWorkbenchView(*out))
}

// @Summary 查询本人提醒偏好
// @Tags M14 通知与工作台
// @Security Bearer
// @Success 200 {object} response.Response[response.ReminderSetting]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/reminder-settings [get]
func (api *WorkbenchAPI) Settings(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	out, err := api.UseCase.Settings(ctx, a)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toReminderSetting(out))
}

// @Summary 配置本人提醒频率与免打扰
// @Tags M14 通知与工作台
// @Security Bearer
// @Accept json
// @Param body body request.SettingInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/reminder-settings [put]
func (api *WorkbenchAPI) Configure(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.SettingInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Configure(ctx, a, spec.SettingInput{Frequency: in.Frequency, OffsetMinutes: in.OffsetMinutes, QuietStart: in.QuietStart, QuietEnd: in.QuietEnd})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type InboxAPI struct{ UseCase usecase.Inbox }

// @Summary 分页查询本人站内提醒
// @Tags M14 通知与工作台
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.SalesNotice]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/inbox [get]
func (api *InboxAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	q, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, q.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toSalesNotice))
}

// @Summary 重新鉴权并打开提醒目标
// @Tags M14 通知与工作台
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.SalesTaskView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/inbox/{id}/target [get]
func (api *InboxAPI) Open(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Open(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toSalesTaskView(*out))
}

// @Summary 标记本人提醒已读
// @Tags M14 通知与工作台
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/inbox/{id}/read [post]
func (api *InboxAPI) Read(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	err := api.UseCase.Read(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
