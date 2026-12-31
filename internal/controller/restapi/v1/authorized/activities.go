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

type ActivityLookupAPI struct{ UseCase usecase.ActivityLookup }

// @Summary 按时间、主体、业务、客户或商机查询沟通记录
// @Tags M08 跟进与日程
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param customerID query string false "UUID"
// @Param opportunityID query string false "UUID"
// @Param kind query string false "kind"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Success 200 {object} response.Response[response.ListPage[response.ActivityView]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/activities [get]
func (api *ActivityLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	q, ok := salesQuery(c, "businessID", "lineID", "customerID", "opportunityID", "kind", "from", "until")
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toActivityView))
}

// @Summary 查看沟通记录及可见关联
// @Tags M08 跟进与日程
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.ActivityView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/activities/{id} [get]
func (api *ActivityLookupAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Get(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toActivityView(*out))
}

type ActivityEditorAPI struct{ UseCase usecase.ActivityEditor }

// @Summary 记录沟通参与人、异议和项目关联
// @Tags M08 跟进与日程
// @Security Bearer
// @Accept json
// @Param body body request.ActivityInput true "请求参数"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param customerID query string false "UUID"
// @Param opportunityID query string false "UUID"
// @Param kind query string false "kind"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/activities [post]
func (api *ActivityEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.ActivityInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, spec.ActivityInput{BusinessID: in.BusinessID, Kind: in.Kind, OccurredAt: in.OccurredAt, Summary: in.Summary, Objection: in.Objection, Participants: in.Participants, OpportunityIDs: in.OpportunityIDs, CustomerID: in.CustomerID})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type AttachmentAccessAPI struct{ UseCase usecase.AttachmentAccess }

// @Summary 上传有用途和有效期的附件
// @Tags M08 跟进与日程
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.AttachmentInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/activities/{id}/attachments [post]
func (api *AttachmentAccessAPI) Add(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 3<<20)
	var in request.AttachmentInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Add(ctx, a, id, spec.AttachmentInput{Name: in.Name, Purpose: in.Purpose, Content: in.Content, ExpiresAt: in.ExpiresAt})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 按次授权读取附件
// @Tags M08 跟进与日程
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.AttachmentView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/attachments/{id} [get]
func (api *AttachmentAccessAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Get(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.AttachmentView{Attachment: toSalesAttachment(out), Content: out.Content})
}

type SalesTaskLookupAPI struct{ UseCase usecase.SalesTaskLookup }

// @Summary 查询行动和日程
// @Tags M08 跟进与日程
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "UUID"
// @Param activityID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Param kind query string false "kind"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Param overdue query bool false "overdue"
// @Success 200 {object} response.Response[response.ListPage[response.SalesTask]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/actions [get]
func (api *SalesTaskLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	q, ok := salesQuery(c, "businessID", "activityID", "ownerID", "state", "kind", "from", "until", "overdue")
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toSalesTask))
}

// @Summary 查询行动及履约历史
// @Tags M08 跟进与日程
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.SalesTaskView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/actions/{id} [get]
func (api *SalesTaskLookupAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Get(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toSalesTaskView(*out))
}

type SalesTaskEditorAPI struct{ UseCase usecase.SalesTaskEditor }

// @Summary 安排承诺、联系、拜访或待办
// @Tags M08 跟进与日程
// @Security Bearer
// @Accept json
// @Param body body request.SalesTaskInput true "请求参数"
// @Param businessID query string false "UUID"
// @Param activityID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Param kind query string false "kind"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Param overdue query bool false "overdue"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/actions [post]
func (api *SalesTaskEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.SalesTaskInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, spec.SalesTaskInput{BusinessID: in.BusinessID, ActivityID: in.ActivityID, ContactID: in.ContactID, Purpose: in.Purpose, Kind: in.Kind, Title: in.Title, DueAt: in.DueAt, RemindAt: in.RemindAt})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 开始、完成或取消行动
// @Tags M08 跟进与日程
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.TaskActionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/actions/{id}/status [post]
func (api *SalesTaskEditorAPI) Act(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.TaskActionInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Act(ctx, a, id, spec.TaskActionInput{Version: in.Version, Action: in.Action, Note: in.Note})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
