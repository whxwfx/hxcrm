package authorized

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type BusinessLookupAPI struct{ UseCase usecase.BusinessLookup }

// @Summary 分页搜索商业主体（含曾用名）
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param search query string false "关键字"
// @Success 200 {object} response.Response[response.ListPage[response.Business]]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/businesses [get]
func (api *BusinessLookupAPI) List(c *gin.Context) {
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.List(c.Request.Context(), middleware.Scope(c), spec.DirectoryQuery{PageQuery: page, Search: c.Query("search")})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toBusiness))
}

// @Summary 查询商业主体（含曾用名）及历史
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Param on query string false "按 YYYY-MM-DD 筛选关联期间，默认返回全部历史"
// @Success 200 {object} response.Response[response.BusinessView]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/businesses/{id} [get]
func (api *BusinessLookupAPI) Get(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	on, ok := queryDay(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Get(c.Request.Context(), middleware.Scope(c), id, on)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toBusinessView(*out))
}

type BusinessEditorAPI struct{ UseCase usecase.BusinessEditor }

// @Summary 登记商业主体
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param body body request.CreateBusiness true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/businesses [post]
func (api *BusinessEditorAPI) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.CreateBusiness
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(c.Request.Context(), middleware.Scope(c), spec.BusinessInput{OrgID: in.OrgID, Name: in.Name, Code: in.Code, Address: in.Address, Phone: in.Phone, Evidence: in.Evidence})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 修订主体、留存更名证据或注销
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.EditBusiness true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/businesses/{id} [patch]
func (api *BusinessEditorAPI) Edit(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.EditBusiness
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Edit(c.Request.Context(), middleware.Scope(c), id, spec.BusinessEditInput{Version: in.Version, Name: in.Name, Address: in.Address, Phone: in.Phone, Evidence: in.Evidence, Cancel: in.Cancel})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 登记资质与有效期
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.Qualification true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/businesses/{id}/qualifications [post]
func (api *BusinessEditorAPI) Qualify(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Qualification
	if !request.Bind(c, &in) {
		return
	}
	start, end, ok := parsePeriod(c, in.ValidFrom, in.ValidUntil)
	if !ok {
		return
	}
	out, err := api.UseCase.Qualify(c.Request.Context(), middleware.Scope(c), entity.Qualification{BusinessID: id, Kind: in.Kind, Number: in.Number, ValidFrom: start, ValidUntil: end, Evidence: in.Evidence})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type LocationLookupAPI struct{ UseCase usecase.LocationLookup }

// @Summary 分页搜索场所
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param search query string false "关键字"
// @Success 200 {object} response.Response[response.ListPage[response.Location]]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/locations [get]
func (api *LocationLookupAPI) List(c *gin.Context) {
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.List(c.Request.Context(), middleware.Scope(c), spec.DirectoryQuery{PageQuery: page, Search: c.Query("search")})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toLocation))
}

// @Summary 查询场所及历史
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Param on query string false "按 YYYY-MM-DD 筛选关联期间，默认返回全部历史"
// @Success 200 {object} response.Response[response.LocationView]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/locations/{id} [get]
func (api *LocationLookupAPI) Get(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	on, ok := queryDay(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Get(c.Request.Context(), middleware.Scope(c), id, on)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toLocationView(*out))
}

type LocationEditorAPI struct{ UseCase usecase.LocationEditor }

// @Summary 登记经营场所
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param body body request.Location true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/locations [post]
func (api *LocationEditorAPI) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Location
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(c.Request.Context(), middleware.Scope(c), entity.Location{DirectoryRecord: entity.DirectoryRecord{OrgID: in.OrgID, Name: in.Name}, Address: in.Address})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 新增经营期间
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.Operation true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/locations/{id}/operations [post]
func (api *LocationEditorAPI) Open(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Operation
	if !request.Bind(c, &in) {
		return
	}
	start, end, ok := parsePeriod(c, in.StartDate, in.EndDate)
	if !ok {
		return
	}
	out, err := api.UseCase.Open(c.Request.Context(), middleware.Scope(c), entity.Operation{LocationID: id, Period: entity.Period{BusinessID: in.BusinessID, StartDate: start, EndDate: end, Evidence: in.Evidence}})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 结束经营期间
// @Tags M03 主体与场所
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.EndPeriod true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/operations/{id}/end [post]
func (api *LocationEditorAPI) End(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.EndPeriod
	if !request.Bind(c, &in) {
		return
	}
	end, err := time.Parse(time.DateOnly, in.EndDate)
	if err != nil {
		badInput(c)
		return
	}
	err = api.UseCase.End(c.Request.Context(), middleware.Scope(c), id, end)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
