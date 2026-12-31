package authorized

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type ResponsibilityAPI struct{ Lookup usecase.ResponsibilityLookup }

// @Summary 盘点授权范围内的业务主责
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param ownerID query string false "负责人 UUID"
// @Param status query string false "状态" Enums(assigned,pending,unassigned)
// @Param page query int false "页码"
// @Param pageSize query int false "每页条数，最大 100"
// @Success 200 {object} response.Response[response.ListPage[response.Responsibility]]
// @Failure 400 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities [get]
func (api *ResponsibilityAPI) List(c *gin.Context) {
	var q request.ResponsibilityQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, ecode.E("List", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	page, err := request.ApplyPage(q.Page, q.PageSize)
	if err != nil {
		response.Fail(c, ecode.E("List", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	query := spec.ResponsibilityQuery{PageQuery: page, Status: q.Status}
	if q.OwnerID != "" {
		id, err := uuid.Parse(q.OwnerID)
		if err != nil {
			response.Fail(c, ecode.E("List", ecode.ErrCodeInvalidRequest, "", err))
			return
		}
		query.OwnerID = &id
	}
	rows, err := api.Lookup.List(c.Request.Context(), middleware.Scope(c), query)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(rows, func(r entity.Responsibility) response.Responsibility {
		return response.Responsibility{ID: r.ID, ResourceType: r.ResourceType, ResourceID: r.ResourceID, OrgID: r.OrgID, OwnerID: r.OwnerID, CreatedBy: r.CreatedBy, Status: r.Status, Version: r.Version}
	}))
}

// @Summary 按版本倒序查询交接审计
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "主责记录 UUID"
// @Param page query int false "页码"
// @Param pageSize query int false "每页条数，最大 100"
// @Success 200 {object} response.Response[response.ListPage[response.ResponsibilityChange]]
// @Failure 400,404 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities/{id}/history [get]
func (api *ResponsibilityAPI) History(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		response.Fail(c, ecode.E("History", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	rows, err := api.Lookup.History(c.Request.Context(), middleware.Scope(c), id, page)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(rows, func(r entity.ResponsibilityChange) response.ResponsibilityChange {
		return response.ResponsibilityChange{Version: r.Version, Action: r.Action, OrgID: r.OrgID, OwnerID: r.OwnerID, ActorID: r.ActorID, RequestID: r.RequestID, CreatedAt: r.CreatedAt}
	}))
}

type ReceiptAPI struct{ Receipt usecase.Receipt }

// @Summary 指定接收人确认交接
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "主责记录 UUID"
// @Param body body request.Accept true "当前版本"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities/{id}/accept [post]
func (api *ReceiptAPI) Accept(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.Accept
	if !request.Bind(c, &in) {
		return
	}
	if err := api.Receipt.Accept(c.Request.Context(), middleware.Scope(c), id, in.Version); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
