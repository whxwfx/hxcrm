package authenticated

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

// @Summary 获取当前 IAM 应用身份、权限清单和运维入口权限
// @Tags CRM
// @Security Bearer
// @Failure 401 {object} response.Response[any] "会话无效"
// @Failure 403 {object} response.Response[any] "权限、范围或强认证不满足"
// @Failure 503 {object} response.Response[any] "IAM 不可用"
// @Success 200 {object} response.Response[response.CurrentUser]
// @Router /api/v1/crm/me [get]
func Me(profiles usecase.CurrentProfile) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope := middleware.Scope(c)
		p, err := profiles.Current(c.Request.Context(), scope.ActorID)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.SuccessWithData(c, "ok", response.CurrentUser{UserID: scope.ActorID, Application: p.Application, ClientID: scope.ClientID, AuthzVersion: scope.AuthzVersion, DisplayName: p.DisplayName, Permissions: p.Permissions})
	}
}
