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

type CommunicationsAPI struct{ UseCase usecase.Communications }

// @Summary 识别当前用途下的可见来电候选
// @Tags M16 通信中心
// @Security Bearer
// @Accept json
// @Param body body request.CallerInput true "请求参数"
// @Success 200 {object} response.Response[[]response.CallerView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/callers [post]
func (api *CommunicationsAPI) Identify(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.CallerInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Identify(ctx, a, spec.CallerInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	rows := project(out, toCallerView)
	response.SuccessWithData(c, "ok", &rows)
}

// @Summary 按渠道流水登记来电或来信
// @Tags M16 通信中心
// @Security Bearer
// @Accept json
// @Param body body request.CommunicationInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/inbound [post]
func (api *CommunicationsAPI) Receive(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.CommunicationInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Receive(ctx, a, spec.CommunicationInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}

// @Summary 预约人工外呼
// @Tags M16 通信中心
// @Security Bearer
// @Accept json
// @Param body body request.CommunicationInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/calls [post]
func (api *CommunicationsAPI) Dial(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.CommunicationInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Dial(ctx, a, spec.CommunicationInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}

// @Summary 建立待审回复
// @Tags M16 通信中心
// @Security Bearer
// @Accept json
// @Param body body request.CommunicationInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/replies [post]
func (api *CommunicationsAPI) Reply(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.CommunicationInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Reply(ctx, a, spec.CommunicationInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}

// @Summary 查询会话及处理状态
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id} [get]
func (api *CommunicationsAPI) Get(c *gin.Context) {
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
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}

// @Summary 最近一百次可见通信
// @Tags M16 通信中心
// @Security Bearer
// @Success 200 {object} response.Response[[]response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions [get]
func (api *CommunicationsAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	out, err := api.UseCase.List(ctx, a)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	rows := project(out, toCommunication)
	response.SuccessWithData(c, "ok", &rows)
}

// @Summary 复核回复
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/reviews [post]
func (api *CommunicationsAPI) Review(c *gin.Context) {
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
	out, err := api.UseCase.Review(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}

// @Summary 停止排队或人工接管
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.Communication]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/stop [post]
func (api *CommunicationsAPI) Stop(c *gin.Context) {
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
	out, err := api.UseCase.Stop(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCommunication(*out))
}
