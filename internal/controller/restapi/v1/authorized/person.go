package authorized

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type PersonLookupAPI struct{ UseCase usecase.PersonLookup }

// @Summary 分页搜索自然人
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param search query string false "关键字"
// @Success 200 {object} response.Response[response.ListPage[response.Person]]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/people [get]
func (api *PersonLookupAPI) List(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", response.MapResult(out, toPerson))
}

// @Summary 查询自然人及历史
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Param on query string false "按 YYYY-MM-DD 筛选关联期间，默认返回全部历史"
// @Success 200 {object} response.Response[response.PersonView]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/people/{id} [get]
func (api *PersonLookupAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toPersonView(*out))
}

type PersonEditorAPI struct{ UseCase usecase.PersonEditor }

// @Summary 登记自然人
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param body body request.Person true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/people [post]
func (api *PersonEditorAPI) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Person
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(c.Request.Context(), middleware.Scope(c), entity.Person{DirectoryRecord: entity.DirectoryRecord{OrgID: in.OrgID, Name: in.Name}, Source: in.Source})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 登记任职
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.Affiliation true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/people/{id}/affiliations [post]
func (api *PersonEditorAPI) Join(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Affiliation
	if !request.Bind(c, &in) {
		return
	}
	start, end, ok := parsePeriod(c, in.StartDate, in.EndDate)
	if !ok {
		return
	}
	out, err := api.UseCase.Join(c.Request.Context(), middleware.Scope(c), entity.Affiliation{PersonID: id, Period: entity.Period{BusinessID: in.BusinessID, StartDate: start, EndDate: end, Evidence: in.Evidence}, Department: in.Department, Title: in.Title})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 结束指定任职
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.EndPeriod true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/affiliations/{id}/end [post]
func (api *PersonEditorAPI) Leave(c *gin.Context) {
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
	err = api.UseCase.Leave(c.Request.Context(), middleware.Scope(c), id, end)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 标注任职对应的业务决策角色
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.DecisionRole true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/affiliations/{id}/roles [post]
func (api *PersonEditorAPI) AssignRole(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.DecisionRole
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.AssignRole(c.Request.Context(), middleware.Scope(c), entity.DecisionRole{AffiliationID: id, BusinessLine: in.BusinessLine, Role: in.Role, Evidence: in.Evidence})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type ContactLookupAPI struct{ UseCase usecase.ContactLookup }

// @Summary 按许可用途查询有效联系方式
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "记录 UUID"
// @Param purpose query string true "许可用途"
// @Param affiliationID query string false "仅限指定有效任职"
// @Success 200 {object} response.Response[[]response.Contact]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/people/{id}/contacts [get]
func (api *ContactLookupAPI) List(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var link *uuid.UUID
	if raw := c.Query("affiliationID"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			badInput(c)
			return
		}
		link = &parsed
	}
	out, err := api.UseCase.List(c.Request.Context(), middleware.Scope(c), spec.ContactQuery{PersonID: id, Purpose: c.Query("purpose"), AffiliationID: link})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	contacts := project(out, toContact)
	response.SuccessWithData(c, "ok", &contacts)
}

type ContactEditorAPI struct{ UseCase usecase.ContactEditor }

// @Summary 登记联系方式和许可
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.Contact true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/people/{id}/contacts [post]
func (api *ContactEditorAPI) Create(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Contact
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(c.Request.Context(), middleware.Scope(c), entity.Contact{PersonID: id, Channel: in.Channel, Value: in.Value, Source: in.Source, Purpose: in.Purpose, Preferred: in.Preferred, Refused: in.Refused, ExpiresAt: in.ExpiresAt})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 更新联系偏好或拒联状态
// @Tags M04 人员与任职
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param id path string true "记录 UUID"
// @Param body body request.Preference true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412,413,500 {object} response.Response[any]
// @Router /api/v1/crm/contacts/{id}/preference [put]
func (api *ContactEditorAPI) Preference(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Preference
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Preference(c.Request.Context(), middleware.Scope(c), id, spec.PreferenceInput{Version: in.Version, Preferred: in.Preferred, Refused: in.Refused})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
