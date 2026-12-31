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

type IntelEventsAPI struct{ UseCase usecase.IntelEvents }

// @Summary 按文号、机关、标题及区域查找归并事件
// @Tags M13 情报与订阅
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param region query string false "辖区"
// @Param lineID query string false "业务 ID"
// @Param search query string false "机关、文号或标题"
// @Success 200 {object} response.Response[response.ListPage[response.IntelEvent]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/events [get]
func (api *IntelEventsAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "lineID")
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, spec.IntelQuery{PageQuery: query.PageQuery, LineID: query.LineID, Region: c.Query("region"), Search: c.Query("search")})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelEvent))
}

// @Summary 查看历次修订、复核记录与现行正式版
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.IntelEventView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/events/{id} [get]
func (api *IntelEventsAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toIntelEventView(*out))
}

// @Summary 分页对照原文和各来源转载
// @Tags M13 情报与订阅
// @Security Bearer
// @Param id path string true "资源 ID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.IntelArticle]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/events/{id}/articles [get]
func (api *IntelEventsAPI) Articles(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	query, ok := salesQuery(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Articles(ctx, a, id, query.PageQuery)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toIntelArticle))
}

// @Summary 按来源录入原文或转载并归并事件
// @Tags M13 情报与订阅
// @Security Bearer
// @Accept json
// @Param body body request.IntelArticleInput true "请求参数"
// @Success 200 {object} response.Response[response.IntelReceiptView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/intelligence/articles [post]
func (api *IntelEventsAPI) Record(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var in request.IntelArticleInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Record(ctx, a, spec.IntelArticleInput{
		SourceID:    in.SourceID,
		ExternalID:  in.ExternalID,
		Issuer:      in.Issuer,
		DocumentNo:  in.DocumentNo,
		Link:        in.Link,
		Title:       in.Title,
		Body:        in.Body,
		Kind:        in.Kind,
		Original:    in.Original,
		Revision:    in.Revision,
		LineID:      in.LineID,
		Region:      in.Region,
		Keywords:    in.Keywords,
		PublishedAt: in.PublishedAt,
		EffectiveAt: in.EffectiveAt,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toIntelReceiptView(*out))
}
