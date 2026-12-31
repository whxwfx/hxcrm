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

type LineCatalogAPI struct{ UseCase usecase.LineCatalog }

// @Summary 分页查询业务目录与来源
// @Tags M06 业务与线索
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.SalesLine]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/sales-lines [get]
func (api *LineCatalogAPI) List(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", response.MapResult(out, toSalesLine))
}

// @Summary 定义业务目录、阶段及线索来源
// @Tags M06 业务与线索
// @Security Bearer
// @Accept json
// @Param body body request.LineInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/sales-lines [post]
func (api *LineCatalogAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.LineInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, spec.LineInput{OrgID: in.OrgID, Name: in.Name, Sources: in.Sources, Stages: in.Stages})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type LeadLookupAPI struct{ UseCase usecase.LeadLookup }

// @Summary 按主体、负责人和业务查询线索
// @Tags M06 业务与线索
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Success 200 {object} response.Response[response.ListPage[response.SalesLead]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/leads [get]
func (api *LeadLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	q, ok := salesQuery(c, "businessID", "lineID", "ownerID", "state")
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toSalesLead))
}

// @Summary 查询线索来源和评估历史
// @Tags M06 业务与线索
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.LeadView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/leads/{id} [get]
func (api *LeadLookupAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toLeadView(*out))
}

type LeadEditorAPI struct{ UseCase usecase.LeadEditor }

// @Summary 登记线索与原始名单行
// @Description 关联 batchID 和 rowNo 时同时校验导入读取权限和批次所属组织。
// @Tags M06 业务与线索
// @Security Bearer
// @Accept json
// @Param body body request.LeadInput true "请求参数"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/leads [post]
func (api *LeadEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.LeadInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, spec.LeadInput{BusinessID: in.BusinessID, LineID: in.LineID, Source: in.Source, BatchID: in.BatchID, RowNo: in.RowNo})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 认领、评估、暂缓、恢复或判定无效
// @Tags M06 业务与线索
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.LeadActionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/leads/{id}/actions [post]
func (api *LeadEditorAPI) Act(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.LeadActionInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Act(ctx, a, id, spec.LeadActionInput{Version: in.Version, Action: in.Action, Note: in.Note, ResumeWhen: in.ResumeWhen})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 分配或回收线索
// @Tags M06 业务与线索
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.AllocateInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/leads/{id}/allocation [post]
func (api *LeadEditorAPI) Allocate(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.AllocateInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Allocate(ctx, a, id, spec.AllocateInput{Version: in.Version, OwnerID: in.OwnerID, Note: in.Note})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type OpportunityCreationAPI struct{ UseCase usecase.OpportunityCreation }

// @Summary 幂等转化为商机
// @Tags M06 业务与线索
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.ConvertInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/leads/{id}/convert [post]
func (api *OpportunityCreationAPI) Convert(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.ConvertInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Convert(ctx, a, id, spec.ConvertInput{Version: in.Version, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}
