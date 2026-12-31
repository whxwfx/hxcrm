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

type MarketAnalysisAPI struct{ UseCase usecase.MarketAnalysis }

// @Summary 查询市场快照
// @Tags M18 统计与市场地图
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param lineID query string false "业务 ID"
// @Param period query string false "YYYY-MM"
// @Success 200 {object} response.Response[response.ListPage[response.MarketSnapshot]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/market-snapshots [get]
func (api *MarketAnalysisAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "lineID")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, LineID: query.LineID, Period: c.Query("period")}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toMarketSnapshot))
}

// @Summary 固定市场样本和观察口径
// @Tags M18 统计与市场地图
// @Security Bearer
// @Accept json
// @Param body body request.MarketInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/market-snapshots [post]
func (api *MarketAnalysisAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	var in request.MarketInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.MarketInput{
		OrgID:            in.OrgID,
		LineID:           in.LineID,
		BatchID:          in.BatchID,
		Region:           in.Region,
		Definition:       in.Definition,
		Period:           in.Period,
		SourceID:         in.SourceID,
		Baseline:         in.Baseline,
		DenominatorKnown: in.DenominatorKnown,
		Targets:          project(in.Targets, func(x request.MarketTargetInput) spec.MarketTargetInput { return spec.MarketTargetInput(x) }),
		BrandIDs:         in.BrandIDs,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 核对全量汇总与分页明细
// @Tags M18 统计与市场地图
// @Security Bearer
// @Param id path string true "资源 ID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.MarketView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/market-snapshots/{id} [get]
func (api *MarketAnalysisAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery}
	out, err := api.UseCase.Get(ctx, a, id, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toMarketView(*out))
}

// @Summary 导出当前有权查看的市场明细
// @Tags M18 统计与市场地图
// @Security Bearer
// @Param id path string true "资源 ID"
// @Produce text/csv
// @Success 200 {file} file
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/market-snapshots/{id}/export [get]
func (api *MarketAnalysisAPI) Export(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Export(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	writeMarketCSV(c, out)
}
