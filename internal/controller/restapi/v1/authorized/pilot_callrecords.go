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

type CallRecordsAPI struct{ UseCase usecase.CallRecords }

// @Summary 登记已获许可的通话录音
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.RecordingInput true "请求参数"
// @Success 200 {object} response.Response[response.RecordingView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/recording [post]
func (api *CallRecordsAPI) Record(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.RecordingInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 6<<20)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Record(ctx, a, id, spec.RecordingInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRecordingView(*out))
}

// @Summary 接收转写结果或人工补录
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.TranscriptInput true "请求参数"
// @Success 200 {object} response.Response[response.RecordingView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/transcripts [post]
func (api *CallRecordsAPI) Transcript(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.TranscriptInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Transcript(ctx, a, id, spec.TranscriptInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRecordingView(*out))
}

// @Summary 按次授权回放
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.RecordingView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/playback [get]
func (api *CallRecordsAPI) Play(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Play(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRecordingView(*out))
}

// @Summary 单独授权导出录音与转写
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.RecordingView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/export [get]
func (api *CallRecordsAPI) Export(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Export(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRecordingView(*out))
}

// @Summary 撤回录音许可并清除文件与转写
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.PilotDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.RecordingView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/erase [post]
func (api *CallRecordsAPI) Erase(c *gin.Context) {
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
	out, err := api.UseCase.Erase(ctx, a, id, spec.PilotDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toRecordingView(*out))
}

// @Summary 提交人工纪要及承诺草稿
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.SummaryInput true "请求参数"
// @Success 200 {object} response.Response[response.CallSummary]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/sessions/{id}/summaries [post]
func (api *CallRecordsAPI) Draft(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.SummaryInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Draft(ctx, a, id, spec.SummaryInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCallSummary(*out))
}

// @Summary 读取摘要和承诺
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.CallSummary]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/summaries/{id} [get]
func (api *CallRecordsAPI) Summary(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	out, err := api.UseCase.Summary(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCallSummary(*out))
}

// @Summary 复核摘要并明确承诺日期
// @Tags M16 通信中心
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.SummaryDecisionInput true "请求参数"
// @Success 200 {object} response.Response[response.CallSummary]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/communication/summaries/{id}/decisions [post]
func (api *CallRecordsAPI) Decide(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	var in request.SummaryDecisionInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Decide(ctx, a, id, spec.SummaryDecisionInput(in))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.SuccessWithData(c, "ok", toCallSummary(*out))
}
