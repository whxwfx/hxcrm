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

type IntelSourcesAPI struct{ UseCase usecase.IntelSources }

// @Summary 查询已登记情报来源
// @Tags M13 情报与订阅
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.IntelSource]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/sources [get]
func (api *IntelSourcesAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, query.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelSource))
}

// @Summary 登记公开或授权来源及域名
// @Tags M13 情报与订阅
// @Security Bearer
// @Accept json
// @Param body body request.IntelSourceInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/sources [post]
func (api *IntelSourcesAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	var in request.IntelSourceInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.IntelSourceInput{
		OrgID:     in.OrgID,
		Name:      in.Name,
		Host:      in.Host,
		Kind:      in.Kind,
		License:   in.License,
		ExpiresAt: in.ExpiresAt,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 停用情报来源
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/sources/{id}/disable [post]
func (api *IntelSourcesAPI) Disable(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	err := api.UseCase.Disable(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type IntelSubscriptionsAPI struct{ UseCase usecase.IntelSubscriptions }

// @Summary 查询本人的订阅和退订历史
// @Tags M13 情报与订阅
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.IntelSubscription]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/subscriptions [get]
func (api *IntelSubscriptionsAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, query.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelSubscription))
}

// @Summary 订阅区域、业务、行业和关键词
// @Tags M13 情报与订阅
// @Security Bearer
// @Accept json
// @Param body body request.IntelSubscriptionInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/subscriptions [post]
func (api *IntelSubscriptionsAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	var in request.IntelSubscriptionInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.IntelSubscriptionInput{
		OrgID:    in.OrgID,
		LineID:   in.LineID,
		SourceID: in.SourceID,
		Region:   in.Region,
		Industry: in.Industry,
		Keywords: in.Keywords,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 取消本人订阅
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/subscriptions/{id}/cancel [post]
func (api *IntelSubscriptionsAPI) Cancel(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	err := api.UseCase.Cancel(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type IntelInboxAPI struct{ UseCase usecase.IntelInbox }

// @Summary 查询本人站内情报通知
// @Tags M13 情报与订阅
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.IntelNotice]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/notices [get]
func (api *IntelInboxAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, query.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelNotice))
}

// @Summary 标记本人通知已读
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/notices/{id}/read [post]
func (api *IntelInboxAPI) SetRead(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	err := api.UseCase.SetRead(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
