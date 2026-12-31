package authorized

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
	"github.com/whxwfx/hxgoai-scaffold/pkg/httpserver"
	"github.com/whxwfx/hxgoai-scaffold/pkg/logger"
)

// TasksAPI 定时任务管理：前端定义何时执行哪个已注册方法。
type TasksAPI struct {
	Tasks usecase.TaskUseCase
}

func NewTasksAPI(tasks usecase.TaskUseCase) *TasksAPI {
	return &TasksAPI{Tasks: tasks}
}

// @Summary 分页查询任务
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param page query int false "页码"
// @Param current query int false "兼容旧版页码"
// @Param pageSize query int false "每页条数，最大 100"
// @Param taskName query string false "任务名称"
// @Param enabled query bool false "启用状态"
// @Param executorType query string false "执行器类型"
// @Success 200 {object} response.Response[response.ListPage[response.ScheduledTask]]
// @Router /api/v1/tasks [get]
func (api *TasksAPI) List(c *gin.Context) {
	var q request.ScheduledTaskQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, ecode.E("TasksAPI.List", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	query, err := q.ToSpec()
	if err != nil {
		response.Fail(c, ecode.E("TasksAPI.List", ecode.ErrCodeInvalidRequest, "", err))
		return
	}
	if q.Page == 0 && q.Current != 0 {
		c.Header("Deprecation", "true")
	}
	result, err := api.Tasks.ListTasks(c.Request.Context(), query)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(result, toScheduledTask))
}

// @Summary 获取任务详情
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "标识"
// @Success 200 {object} response.Response[response.ScheduledTask]
// @Router /api/v1/tasks/{id} [get]
func (api *TasksAPI) Get(c *gin.Context) {
	id := c.Param("id")
	view, err := api.Tasks.GetTask(c.Request.Context(), id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toScheduledTask(view))
}

// @Summary 创建任务
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Accept json
// @Param body body request.ScheduledTaskCreate true "请求体"
// @Success 200 {object} response.Response[response.ScheduledTask]
// @Router /api/v1/tasks [post]
func (api *TasksAPI) Create(c *gin.Context) {
	var body request.ScheduledTaskCreate
	if !request.Bind(c, &body) {
		return
	}
	view, err := api.Tasks.CreateTask(c.Request.Context(), body.ToSpec())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toScheduledTask(view))
}

// @Summary 更新任务
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "标识"
// @Accept json
// @Param body body request.ScheduledTaskUpdate true "请求体"
// @Success 200 {object} response.Response[response.ScheduledTask]
// @Router /api/v1/tasks/{id} [put]
func (api *TasksAPI) Update(c *gin.Context) {
	id := c.Param("id")
	var body request.ScheduledTaskUpdate
	if !request.Bind(c, &body) {
		return
	}
	view, err := api.Tasks.UpdateTask(c.Request.Context(), id, body.ToSpec())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toScheduledTask(view))
}

// @Summary 删除任务
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "标识"
// @Success 200 {object} response.Response[bool]
// @Router /api/v1/tasks/{id} [delete]
func (api *TasksAPI) Delete(c *gin.Context) {
	if err := api.Tasks.DeleteTask(c.Request.Context(), c.Param("id")); err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", true)
}

// @Summary 设置任务启用状态
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "标识"
// @Param enabled query bool false "是否启用，默认 true"
// @Success 200 {object} response.Response[bool]
// @Router /api/v1/tasks/{id}/enabled [put]
func (api *TasksAPI) SetEnabled(c *gin.Context) {
	id := c.Param("id")
	enabled, err := strconv.ParseBool(c.DefaultQuery("enabled", "true"))
	if err != nil {
		response.Fail(c, ecode.E("TasksAPI.SetEnabled", ecode.ErrCodeInvalidRequest, err.Error(), err))
		return
	}
	if err := api.Tasks.SetTaskStatus(c.Request.Context(), id, enabled); err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", true)
}

// @Summary 手动执行任务
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Param id path string true "标识"
// @Success 200 {object} response.Response[response.TaskTrigger]
// @Router /api/v1/tasks/{id}/trigger [post]
func (api *TasksAPI) Trigger(c *gin.Context) {
	logID, err := api.Tasks.TriggerTask(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Request = c.Request.WithContext(logger.WithExecutionID(c.Request.Context(), logID))
	response.SuccessWithData(c, "ok", response.TaskTrigger{LogID: logID})
}

// @Summary 列出已注册任务方法
// @Tags tasks
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Success 200 {object} response.Response[[]response.TaskMethod]
// @Router /api/v1/tasks/methods [get]
func (api *TasksAPI) ListMethods(c *gin.Context) {
	methods, err := api.Tasks.ListMethods(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	out := make([]response.TaskMethod, 0, len(methods))
	for _, m := range methods {
		if m == nil {
			continue
		}
		out = append(out, response.TaskMethod{Name: m.Name, Description: m.Description})
	}
	response.SuccessWithData(c, "ok", out)
}

func (api *TasksAPI) Mount(g *gin.RouterGroup) {
	g.GET("", api.List)
	g.GET("/methods", api.ListMethods)
	g.GET("/:id", api.Get)
	g.POST("", api.Create)
	g.PUT("/:id", api.Update)
	g.DELETE("/:id", api.Delete)
	g.POST("/:id/trigger", httpserver.WithoutWriteDeadline(), api.Trigger)
	g.PUT("/:id/enabled", api.SetEnabled)
}

func toScheduledTask(v *spec.ScheduledTaskView) response.ScheduledTask {
	if v == nil {
		return response.ScheduledTask{}
	}
	return response.ScheduledTask{
		ID:           v.ID,
		Name:         v.Name,
		Description:  v.Description,
		Schedule:     v.Schedule,
		WithSeconds:  v.WithSeconds,
		ExecutorType: v.ExecutorType,
		Group:        v.Group, Policy: v.Policy, Retry: v.Retry, TimeoutSec: v.TimeoutSec,
		ExecutorConfig: v.ExecutorConfig,
		Enabled:        v.Enabled,
		LastStart:      v.LastStart,
		LastEnd:        v.LastEnd,
		NextRun:        v.NextRun,
		Success:        v.Success,
		Failure:        v.Failure,
		LastError:      v.LastError,
		LastCostMs:     v.LastCost.Milliseconds(),
		Status:         v.Status,
		Percent:        v.Percent,
	}
}
