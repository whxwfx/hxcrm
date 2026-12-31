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

type OpportunityLookupAPI struct{ UseCase usecase.OpportunityLookup }

// @Summary 分页查询商机与复查日
// @Tags M07 商机与销售阶段
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Param stage query string false "stage"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Success 200 {object} response.Response[response.ListPage[response.Opportunity]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/opportunities [get]
func (api *OpportunityLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	q, ok := salesQuery(c, "businessID", "lineID", "ownerID", "state", "stage", "from", "until")
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toOpportunity))
}

// @Summary 查询商机、决策链、阶段历史和协作者
// @Tags M07 商机与销售阶段
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.OpportunityView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/opportunities/{id} [get]
func (api *OpportunityLookupAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toOpportunityView(*out))
}

// @Summary 为可见主体直接创建商机
// @Tags M07 商机与销售阶段
// @Security Bearer
// @Accept json
// @Param body body request.OpportunityInput true "请求参数"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Param stage query string false "stage"
// @Param from query string false "RFC3339 起点，含"
// @Param until query string false "RFC3339 终点，不含"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/opportunities [post]
func (api *OpportunityCreationAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.OpportunityInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, spec.OpportunityInput{BusinessID: in.BusinessID, LineID: in.LineID, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 基于失单商机另开一轮
// @Tags M07 商机与销售阶段
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.ConvertInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/opportunities/{id}/restart [post]
func (api *OpportunityCreationAPI) Restart(c *gin.Context) {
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

	out, err := api.UseCase.Restart(ctx, a, id, spec.ConvertInput{Version: in.Version, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type OpportunityEditorAPI struct{ UseCase usecase.OpportunityEditor }

// @Summary 确认需求、推进、预测、暂停、恢复或失单
// @Tags M07 商机与销售阶段
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.OpportunityActionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/opportunities/{id}/actions [post]
func (api *OpportunityEditorAPI) Act(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.OpportunityActionInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Act(ctx, a, id, spec.OpportunityActionInput{Version: in.Version, Action: in.Action, Stage: in.Stage, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep, AmountCents: in.AmountCents, Probability: in.Probability, ExpectedAt: in.ExpectedAt, ReviewAt: in.ReviewAt, Note: in.Note})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 核实签署凭证和条件并记录赢单
// @Tags M07 商机与销售阶段
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.WinInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/opportunities/{id}/win [post]
func (api *OpportunityEditorAPI) Win(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.WinInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Win(ctx, a, id, spec.WinInput{Version: in.Version, Evidence: in.Evidence, Conditions: in.Conditions})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
