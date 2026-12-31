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

type AutomationAPI struct{ UseCase usecase.Automation }

// @Summary 定义单步事件和时间条件
// @Tags M17 规则与自动化
// @Security Bearer
// @Accept json
// @Param body body request.RuleInput true "请求参数"
// @Success 200 {object} response.Response[response.AutomationRule]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules [post]
func (api *AutomationAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.RuleInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.RuleInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toAutomationRule(*out))
}

// @Summary 查看规则及版本
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.AutomationRule]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id} [get]
func (api *AutomationAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toAutomationRule(*out))
}

// @Summary 基于真实业务版本模拟命中
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.RuleFactView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id}/simulations [post]
func (api *AutomationAPI) Simulate(c *gin.Context) {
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
	out, err := api.UseCase.Simulate(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRuleFactView(*out))
}

// @Summary 独立审批发布规则
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.AutomationRule]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id}/reviews [post]
func (api *AutomationAPI) Review(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toAutomationRule(*out))
}

// @Summary 授权执行人启用发布版本
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.AutomationRule]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id}/activation [post]
func (api *AutomationAPI) Activate(c *gin.Context) {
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
	out, err := api.UseCase.Activate(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toAutomationRule(*out))
}

// @Summary 暂停或永久停用并取消积压
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.AutomationRule]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id}/stop [post]
func (api *AutomationAPI) Stop(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toAutomationRule(*out))
}
