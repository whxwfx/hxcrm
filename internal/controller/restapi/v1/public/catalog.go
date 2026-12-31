package public

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

// CatalogAPI 公开读取已发布目录条目。
type CatalogAPI struct {
	Catalog usecase.CatalogUseCase
}

func NewCatalogAPI(catalog usecase.CatalogUseCase) *CatalogAPI {
	return &CatalogAPI{Catalog: catalog}
}

func (api *CatalogAPI) Mount(r *gin.RouterGroup) {
	r.GET("/catalog-entry", api.Get)
}

// Get 读取已发布目录条目。
// @Summary 读取已发布目录条目
// @Tags catalog
// @Param id query string true "条目 ID"
// @Success 200 {object} response.Response[response.CatalogEntry]
// @Router /api/v1/catalog-entry [get]
func (api *CatalogAPI) Get(c *gin.Context) {
	var q request.CatalogEntryQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, ecode.E("CatalogAPI.Get", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	view, err := api.Catalog.GetCatalogEntry(c.Request.Context(), spec.CatalogEntryQuery{ID: q.ID})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.CatalogEntry{ID: view.ID, Title: view.Title})
}
