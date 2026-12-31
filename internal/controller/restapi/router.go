package restapi

import (
	"github.com/gin-gonic/gin"

	v1 "github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1"
)

// NewRouter 只组织协议分组，各实现包负责一次性安装对应的认证和授权链。
func NewRouter(app *gin.Engine, ctrl *v1.V1) {
	app.Static("/static", "static")
	api := app.Group("/api/v1")
	ctrl.MountPublic(api)
	ctrl.MountAuthenticated(api)
	ctrl.MountAuthorized(api)
	ctrl.MountSensitive(api)
}
