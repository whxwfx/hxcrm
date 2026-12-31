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

type IntelReviewAPI struct{ UseCase usecase.IntelReview }

// @Summary 查询待复核的暂停商机及命中依据
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.IntelImpact]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/editions/{id}/candidates [get]
func (api *IntelReviewAPI) Candidates(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Candidates(ctx, a, id, query.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelImpact))
}

// @Summary 人工发布、驳回或撤回版本
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.IntelDecisionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/editions/{id}/decisions [post]
func (api *IntelReviewAPI) Decide(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	var in request.IntelDecisionInput
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Decide(ctx, a, id, spec.IntelDecisionInput{
		Version: in.Version,
		Action:  in.Action,
		Note:    in.Note,
		Targets: project(in.Targets, func(x request.IntelTargetInput) spec.IntelTargetInput { return spec.IntelTargetInput(x) }),
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 查看已复核且当前可见的影响对象
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.IntelImpact]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/editions/{id}/impacts [get]
func (api *IntelReviewAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, id, query.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelImpact))
}
