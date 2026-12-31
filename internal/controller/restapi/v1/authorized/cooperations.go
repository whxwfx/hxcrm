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

type CooperationLookupAPI struct{ UseCase usecase.CooperationLookup }

// @Summary 查询合作
// @Tags M11 合作与运营
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "主体 ID"
// @Param lineID query string false "业务 ID"
// @Param state query string false "状态"
// @Success 200 {object} response.Response[response.ListPage[response.Cooperation]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/cooperations [get]
func (api *CooperationLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "businessID", "lineID", "state")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, BusinessID: query.BusinessID, LineID: query.LineID, State: query.State}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toCooperation))
}

// @Summary 查看履约义务、项目成员和上线进度
// @Tags M11 合作与运营
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.CooperationView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/cooperations/{id} [get]
func (api *CooperationLookupAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toCooperationView(*out))
}

type CooperationEditorAPI struct{ UseCase usecase.CooperationEditor }

// @Summary 登记合作与实施场所
// @Tags M11 合作与运营
// @Security Bearer
// @Accept json
// @Param body body request.CooperationInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/cooperations [post]
func (api *CooperationEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.CooperationInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.CooperationInput{
		CustomerID:  in.CustomerID,
		LineID:      in.LineID,
		ContractID:  in.ContractID,
		Scope:       in.Scope,
		Outstanding: in.Outstanding,
		LocationIDs: in.LocationIDs,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 登记安装、培训、上线、投诉、续费及状态变化
// @Tags M11 合作与运营
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.OperationActionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/cooperations/{id}/actions [post]
func (api *CooperationEditorAPI) Act(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.OperationActionInput
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Act(ctx, a, id, spec.OperationActionInput{
		Version:     in.Version,
		Action:      in.Action,
		Note:        in.Note,
		Outstanding: in.Outstanding,
		LocationID:  in.LocationID,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 主责人增减项目成员
// @Tags M11 合作与运营
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.TeamInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/cooperations/{id}/members [post]
func (api *CooperationEditorAPI) Team(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.TeamInput
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Team(ctx, a, id, spec.TeamInput{AssignmentVersion: in.AssignmentVersion, UserID: in.UserID, Remove: in.Remove})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
