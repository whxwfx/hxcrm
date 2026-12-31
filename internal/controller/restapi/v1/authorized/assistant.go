package authorized

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type AssistantAPI struct {
	Analysis usecase.AssistantAnalysis
	Review   usecase.AdviceReview
}

func toAdviceEvidence(v entity.AdviceEvidence) response.AdviceEvidence {
	return response.AdviceEvidence{Kind: v.Kind, ID: v.ID, Version: v.Version, AssignmentVersion: v.AssignmentVersion, Source: v.Source, Detail: v.Detail}
}
func toAdvice(v entity.Advice) response.Advice {
	out := response.Advice{ID: v.ID,
		OrgID:         v.OrgID,
		ActorID:       v.ActorID,
		BusinessID:    v.BusinessID,
		LineID:        v.LineID,
		Tool:          v.Tool,
		SubjectID:     v.SubjectID,
		OpportunityID: v.OpportunityID,
		Facts:         project(v.Facts, toAdviceEvidence),
		Refs:          v.Refs,
		Title:         v.Title,
		Kind:          v.Kind,
		State:         v.State,
		Failure:       v.Failure,
		Model:         v.Model,
		Template:      v.Template,
		Tokens:        v.Tokens,
		CostMicros:    v.CostMicros,
		Steps:         v.Steps,
		Manual:        v.Manual,
		RequestID:     v.RequestID,
		CreatedAt:     v.CreatedAt,
		Version:       v.Version,
		TaskID:        v.TaskID,
		DecidedBy:     v.DecidedBy,
		DecidedAt:     v.DecidedAt,
		Note:          v.Note}
	for _, ref := range v.Refs {
		if ref > 1 && ref <= len(out.Facts) {
			out.Profile = append(out.Profile, out.Facts[ref-1])
		}
	}
	return out
}

// @Summary 预览可见证据
// @Tags M15 AI 助手
// @Security Bearer
// @Accept json
// @Param body body request.AssistantInput true "请求参数"
// @Success 200 {object} response.Response[response.AssistantContextView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/assistant/context [post]
func (api *AssistantAPI) Preview(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.AssistantInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.Analysis.Preview(ctx, a, spec.AssistantInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.AssistantContextView{OrgID: out.OrgID, Facts: project(out.Facts, toAdviceEvidence)})
}

// @Summary 生成带引用的建议
// @Tags M15 AI 助手
// @Security Bearer
// @Accept json
// @Param body body request.AssistantInput true "请求参数"
// @Success 200 {object} response.Response[response.Advice]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/assistant/suggestions [post]
func (api *AssistantAPI) Generate(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	var in request.AssistantInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.Analysis.Generate(ctx, a, spec.AssistantInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toAdvice(*out))
}

// @Summary 复查建议和证据时效
// @Tags M15 AI 助手
// @Security Bearer
// @Param id path string true "建议 ID"
// @Success 200 {object} response.Response[response.Advice]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/assistant/suggestions/{id} [get]
func (api *AssistantAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.Review.Get(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toAdvice(*out))
}

// @Summary 补录手工建议
// @Tags M15 AI 助手
// @Security Bearer
// @Param id path string true "建议 ID"
// @Accept json
// @Param body body request.ManualAdviceInput true "请求参数"
// @Success 200 {object} response.Response[response.Advice]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/assistant/suggestions/{id}/manual [post]
func (api *AssistantAPI) Manual(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	var in request.ManualAdviceInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.Review.Manual(ctx, a, id, spec.ManualAdviceInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toAdvice(*out))
}

// @Summary 确认创建行动、驳回或标记失效
// @Tags M15 AI 助手
// @Security Bearer
// @Param id path string true "建议 ID"
// @Accept json
// @Param body body request.AdviceDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.Advice]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/assistant/suggestions/{id}/decisions [post]
func (api *AssistantAPI) Decide(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	var in request.AdviceDecisionInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.Review.Decide(ctx, a, id, spec.AdviceDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toAdvice(*out))
}

// @Summary 查看本人在指定业务的建议用量
// @Tags M15 AI 助手
// @Security Bearer
// @Param lineID query string true "业务 ID"
// @Success 200 {object} response.Response[response.AdviceUsageView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/assistant/usage [get]
func (api *AssistantAPI) Usage(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	line, err := uuid.Parse(c.Query("lineID"))
	if err != nil {
		badInput(c)
		return
	}

	out, err := api.Review.Usage(ctx, a, line)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.AdviceUsageView(*out))
}
