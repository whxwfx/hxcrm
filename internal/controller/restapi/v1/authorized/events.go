package authorized

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

// EventsAPI 事件中心管理接口（需授权）。
type EventsAPI struct {
	Events usecase.EventUseCase
}

func NewEventsAPI(events usecase.EventUseCase) *EventsAPI {
	return &EventsAPI{Events: events}
}

// GetHealth 查询事件中心健康状态。
// @Summary 事件中心健康
// @Tags events
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Success 200 {object} response.Response[response.EventHealth]
// @Router /api/v1/events/health [get]
func (api *EventsAPI) GetHealth(c *gin.Context) {
	view, err := api.Events.GetHealth(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toEventHealth(view))
}

// GetStats 查询本实例的实时概览：进程内计数，以及本实例事件日志文件最近 50 条。
// 跨重启、可分页的活动记录用 GET /events/history，两者数据源不同。
// @Summary 事件中心实时概览
// @Description 进程内计数加本实例事件日志最近 50 条。持久历史见 /events/history。
// @Tags events
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Success 200 {object} response.Response[response.EventStats]
// @Router /api/v1/events/stats [get]
func (api *EventsAPI) GetStats(c *gin.Context) {
	view, err := api.Events.GetStats(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toEventStats(view))
}

func (api *EventsAPI) Mount(g *gin.RouterGroup) {
	api.mount(g)
}

func (api *EventsAPI) mount(g *gin.RouterGroup) {
	g.GET("/health", api.GetHealth)
	g.GET("/stats", api.GetStats)
}

func toEventHealth(v *spec.EventHealthView) response.EventHealth {
	if v == nil {
		return response.EventHealth{}
	}
	return response.EventHealth{
		Healthy:   v.Healthy,
		Running:   v.Running,
		LastError: v.LastError,
		CheckedAt: v.CheckedAt,
	}
}

func toEventStats(v *spec.EventStatsView) response.EventStats {
	if v == nil {
		return response.EventStats{}
	}
	recent := make([]response.EventRecord, len(v.Recent))
	for i, r := range v.Recent {
		recent[i] = response.EventRecord(r)
	}
	return response.EventStats{
		Recent:      recent,
		Published:   v.Published,
		Consumed:    v.Consumed,
		Failed:      v.Failed,
		Pending:     v.Pending,
		Subscribers: v.Subscribers,
	}
}
