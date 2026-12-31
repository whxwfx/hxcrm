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

type SourceSetupAPI struct{ UseCase usecase.SourceSetup }

// @Summary 登记名单授权、使用期限和列映射
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param body body request.Source true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/import-sources [post]
func (api *SourceSetupAPI) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Source
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(c.Request.Context(), middleware.Scope(c), spec.SourceInput{OrgID: in.OrgID, Name: in.Name, Purpose: in.Purpose, Permission: in.Permission, ExpiresAt: in.ExpiresAt, Mapping: in.Mapping})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type ImportLookupAPI struct{ UseCase usecase.ImportLookup }

// @Summary 分页查询名单来源
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.ImportSource]]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/import-sources [get]
func (api *ImportLookupAPI) Sources(c *gin.Context) {
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.Sources(c.Request.Context(), middleware.Scope(c), page)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toImportSource))
}

// @Summary 分页查询导入批次
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Success 200 {object} response.Response[response.ListPage[response.ImportBatch]]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports [get]
func (api *ImportLookupAPI) Batches(c *gin.Context) {
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.Batches(c.Request.Context(), middleware.Scope(c), page)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toImportBatch))
}

// @Summary 获取进度、重复指纹和对账统计
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.ImportView]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id} [get]
func (api *ImportLookupAPI) Batch(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Batch(c.Request.Context(), middleware.Scope(c), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toImportView(*out))
}

// @Summary 逐行查询预览、复核及导入结果
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param result query string false "逐行结果或回退复核" Enums(create,update,skip,review,failed,rollback_review)
// @Success 200 {object} response.Response[response.ListPage[response.ImportRow]]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id}/rows [get]
func (api *ImportLookupAPI) Rows(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.Rows(c.Request.Context(), middleware.Scope(c), spec.ImportRowQuery{BatchID: id, PageQuery: page, Result: c.Query("result")})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toImportRow))
}

type ImportSubmissionAPI struct{ UseCase usecase.ImportSubmission }

// @Summary 按来源列映射预览，单批最多 20000 行
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param body body request.Preview true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/preview [post]
func (api *ImportSubmissionAPI) Preview(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 20<<20)
	var in request.Preview
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Preview(c.Request.Context(), middleware.Scope(c), spec.PreviewInput{SourceID: in.SourceID, CollectedAt: in.CollectedAt, Rows: in.Rows})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 提交或恢复异步导入
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id}/commit [post]
func (api *ImportSubmissionAPI) Commit(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	err := api.UseCase.Commit(c.Request.Context(), middleware.Scope(c), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 取消后续处理，保留进度
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id}/cancel [post]
func (api *ImportSubmissionAPI) Cancel(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	err := api.UseCase.Cancel(c.Request.Context(), middleware.Scope(c), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type ImportReviewAPI struct{ UseCase usecase.ImportReview }

// @Summary 独立复核指定行
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.Review true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id}/review [post]
func (api *ImportReviewAPI) Review(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Review
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Review(c.Request.Context(), middleware.Scope(c), id, spec.ReviewInput{RowNo: in.RowNo, Decision: in.Decision, Evidence: in.Evidence, BusinessID: in.BusinessID, Version: in.Version})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

type ImportRecoveryAPI struct{ UseCase usecase.ImportRecovery }

// @Summary 预览回退影响和需复核数量
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.RollbackView]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id}/rollback-impact [get]
func (api *ImportRecoveryAPI) Impact(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Impact(c.Request.Context(), middleware.Scope(c), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toRollbackView(out))
}

// @Summary 按写入版本回退安全项
// @Tags M02 导入
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Success 200 {object} response.Response[response.RollbackView]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/imports/{id}/rollback [post]
func (api *ImportRecoveryAPI) Rollback(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Rollback(c.Request.Context(), middleware.Scope(c), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toRollbackView(out))
}
