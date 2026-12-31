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

type DeliveryAPI struct{ UseCase usecase.Delivery }

// @Summary 执行到期发送或有限重试
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/dispatch [post]
func (api *DeliveryAPI) Send(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.PilotDecisionInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Send(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}

// @Summary 按原请求核对未知回执
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/reconcile [post]
func (api *DeliveryAPI) Reconcile(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.PilotDecisionInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Reconcile(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}
