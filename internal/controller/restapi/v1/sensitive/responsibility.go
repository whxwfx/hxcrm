package sensitive

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type ResponsibilityAPI struct {
	Management usecase.ResponsibilityManagement
}

// @Summary 登记业务对象的部门和负责人
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param body body request.RegisterResponsibility true "业务对象和归属"
// @Success 200 {object} response.Response[response.ResponsibilityID]
// @Failure 400,409,412 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities [post]
func (api *ResponsibilityAPI) Register(c *gin.Context) {
	var in request.RegisterResponsibility
	if !request.Bind(c, &in) {
		return
	}
	id, err := api.Management.Register(c.Request.Context(), middleware.Scope(c), spec.RegisterResponsibilityInput{
		ResourceType: in.ResourceType, ResourceID: in.ResourceID, OrgID: in.OrgID, OwnerID: in.OwnerID,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResponsibilityID{ID: id})
}

// @Summary 将停用人员在授权范围内的主责退回待分配池
// @Description 同步清除协作权、回收未结线索、暂停处理中的导入和执行中的规则、取消待发通信。count 仅统计释放的主责。
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param body body request.ReleaseInactive true "停用人员"
// @Success 200 {object} response.Response[response.Released]
// @Failure 400,412 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities/release-inactive [post]
func (api *ResponsibilityAPI) ReleaseInactive(c *gin.Context) {
	var in request.ReleaseInactive
	if !request.Bind(c, &in) {
		return
	}
	n, err := api.Management.ReleaseInactive(c.Request.Context(), middleware.Scope(c), in.OwnerID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.Released{Count: n})
}

// @Summary 指定接收人，进入待接收状态
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "主责记录 UUID"
// @Param body body request.Transfer true "当前版本、目标部门和接收人"
// @Success 200 {object} response.Response[any]
// @Failure 400,404,409,412 {object} response.Response[any]
// @Router /api/v1/crm/responsibilities/{id}/transfer [post]
func (api *ResponsibilityAPI) Transfer(c *gin.Context) {
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.Transfer
	if !request.Bind(c, &in) {
		return
	}
	err := api.Management.Transfer(c.Request.Context(), middleware.Scope(c), spec.TransferInput{ID: id, Version: in.Version, OwnerID: in.OwnerID, OrgID: in.OrgID})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
