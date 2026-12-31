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

type MetricSourcesAPI struct{ UseCase usecase.MetricSources }

// @Summary 查询授权口径
// @Tags M12 经营指标接入
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param lineID query string false "业务 ID"
// @Success 200 {object} response.Response[response.ListPage[response.MetricSource]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources [get]
func (api *MetricSourcesAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "lineID")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, LineID: query.LineID}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toMetricSource))
}

// @Summary 配置指标来源、单位与授权期限
// @Tags M12 经营指标接入
// @Security Bearer
// @Accept json
// @Param body body request.SourceAuthInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources [post]
func (api *MetricSourcesAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.SourceAuthInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.SourceAuthInput{
		OrgID:      in.OrgID,
		LineID:     in.LineID,
		System:     in.System,
		Metric:     in.Metric,
		Unit:       in.Unit,
		Permission: in.Permission,
		ExpiresAt:  in.ExpiresAt,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 按主体标识确认外部映射
// @Tags M12 经营指标接入
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.BindingInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources/{id}/bindings [post]
func (api *MetricSourcesAPI) Bind(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.BindingInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Bind(ctx, a, id, spec.BindingInput{ExternalID: in.ExternalID, BusinessID: in.BusinessID, Evidence: in.Evidence})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 查询已确认映射
// @Tags M12 经营指标接入
// @Security Bearer
// @Param id path string true "资源 ID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "主体 ID"
// @Success 200 {object} response.Response[response.ListPage[response.MetricBinding]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources/{id}/bindings [get]
func (api *MetricSourcesAPI) Bindings(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	query, ok := salesQuery(c, "businessID")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, BusinessID: query.BusinessID}
	out, err := api.UseCase.Bindings(ctx, a, id, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toMetricBinding))
}

type MetricSyncAPI struct{ UseCase usecase.MetricSync }

// @Summary 接收期间汇总并隔离异常事件
// @Tags M12 经营指标接入
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.MetricInput true "请求参数"
// @Success 200 {object} response.Response[response.MetricEvent]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources/{id}/events [post]
func (api *MetricSyncAPI) Sync(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.MetricInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Sync(ctx, a, id, spec.MetricInput{
		EventID:    in.EventID,
		ExternalID: in.ExternalID,
		Period:     in.Period,
		Revision:   in.Revision,
		Value:      in.Value,
		Complete:   in.Complete,
		OccurredAt: in.OccurredAt,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toMetricEvent(*out))
}

// @Summary 核查历史修订和隔离事件
// @Tags M12 经营指标接入
// @Security Bearer
// @Param id path string true "资源 ID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param period query string false "YYYY-MM"
// @Param externalID query string false "外部标识"
// @Param state query string false "状态"
// @Success 200 {object} response.Response[response.ListPage[response.MetricEvent]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources/{id}/events [get]
func (api *MetricSyncAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	query, ok := salesQuery(c, "state")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, Period: c.Query("period"), ExternalID: c.Query("externalID"), State: query.State}
	out, err := api.UseCase.List(ctx, a, id, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toMetricEvent))
}

// @Summary 复核未匹配记录并汇总最新完整版本
// @Tags M12 经营指标接入
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.ReconcileInput true "请求参数"
// @Success 200 {object} response.Response[response.ReconcileView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/metric-sources/{id}/reconcile [post]
func (api *MetricSyncAPI) Reconcile(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.ReconcileInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Reconcile(ctx, a, id, spec.ReconcileInput{Period: in.Period, Expected: in.Expected})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toReconcileView(*out))
}
