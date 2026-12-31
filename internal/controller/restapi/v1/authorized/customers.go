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

type CustomerLookupAPI struct{ UseCase usecase.CustomerLookup }

// @Summary 分页查询当前及历史客户
// @Tags M09 客户与交接
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Success 200 {object} response.Response[response.ListPage[response.Customer]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/customers [get]
func (api *CustomerLookupAPI) List(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", response.MapResult(out, toCustomer))
}

// @Summary 查看客户分级、业务凭证、归属与历史
// @Tags M09 客户与交接
// @Security Bearer
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.CustomerView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/customers/{id} [get]
func (api *CustomerLookupAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toCustomerView(*out))
}

type CustomerEditorAPI struct{ UseCase usecase.CustomerEditor }

// @Summary 核实客户凭证并登记唯一客户主档
// @Description proofType 为 effective 时 evidence 填同主体、同业务的已生效合同编号，须具备合同读取权限。
// @Tags M09 客户与交接
// @Security Bearer
// @Accept json
// @Param body body request.CustomerInput true "请求参数"
// @Param businessID query string false "UUID"
// @Param lineID query string false "UUID"
// @Param ownerID query string false "UUID"
// @Param state query string false "state"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/customers [post]
func (api *CustomerEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.CustomerInput
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, spec.CustomerInput{BusinessID: in.BusinessID, LineID: in.LineID, OwnerID: in.OwnerID, Tier: in.Tier, ProofType: in.ProofType, Evidence: in.Evidence})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 更新客户分级或单项业务状态
// @Description verify 使用 effective 凭证时按 evidence 核验已生效合同编号及其读取范围。
// @Tags M09 客户与交接
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.CustomerActionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/customers/{id}/actions [post]
func (api *CustomerEditorAPI) Act(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.CustomerActionInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Act(ctx, a, id, spec.CustomerActionInput{Version: in.Version, Action: in.Action, LineID: in.LineID, Tier: in.Tier, ProofType: in.ProofType, Evidence: in.Evidence, Note: in.Note})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type SalesCollaborationAPI struct{ UseCase usecase.SalesCollaboration }

// @Summary 维护商机或客户协作者
// @Tags M09 客户与交接
// @Security Bearer
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.CollaborationInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities/{id}/members [post]
func (api *SalesCollaborationAPI) Set(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.CollaborationInput
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Set(ctx, a, id, spec.CollaborationInput{Version: in.Version, UserID: in.UserID, Remove: in.Remove})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
