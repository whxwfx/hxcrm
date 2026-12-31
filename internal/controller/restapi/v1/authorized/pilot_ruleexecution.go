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

type RuleExecutionAPI struct{ UseCase usecase.RuleExecution }

// @Summary 复查并执行当前命中事件
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.RuleRun]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id}/runs [post]
func (api *RuleExecutionAPI) Run(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Run(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRuleRun(*out))
}

// @Summary 查询最近一百次执行结果
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[[]response.RuleRun]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/rules/{id}/runs [get]
func (api *RuleExecutionAPI) Runs(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Runs(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	rows := project(out, toRuleRun)
	response.SuccessWithData(c, "ok", &rows)
}

// @Summary 补偿未完成动作或登记人工纠正
// @Tags M17 规则与自动化
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.RuleRun]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/automation/runs/{id}/compensation [post]
func (api *RuleExecutionAPI) Compensate(c *gin.Context) {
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
	out, err := api.UseCase.Compensate(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRuleRun(*out))
}
