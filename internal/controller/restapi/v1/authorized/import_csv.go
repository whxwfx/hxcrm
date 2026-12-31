package authorized

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// @Summary 上传 UTF-8 CSV 名单并预览
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept text/csv
// @Param sourceID query string true "来源 UUID"
// @Param collectedAt query string true "RFC3339 采集时间"
// @Param file body string true "带表头的 CSV 原文，最大 20 MiB"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/preview-csv [post]
func (api *ImportSubmissionAPI) PreviewCSV(c *gin.Context) {
	id, err := uuid.Parse(c.Query("sourceID"))
	if err != nil {
		badInput(c)
		return
	}
	collected, err := time.Parse(time.RFC3339, c.Query("collectedAt"))
	if err != nil {
		badInput(c)
		return
	}
	rows, err := request.ReadImportCSV(http.MaxBytesReader(c.Writer, c.Request.Body, 20<<20))
	if err != nil {
		if _, large := errors.AsType[*http.MaxBytesError](err); large {
			response.Fail(c, ecode.E("PreviewCSV", ecode.ErrCodePayloadTooLarge, "", err))
		} else {
			badInput(c)
		}
		return
	}
	out, err := api.UseCase.Preview(c.Request.Context(), middleware.Scope(c), spec.PreviewInput{SourceID: id, CollectedAt: collected, Rows: rows})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}
