package restapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	swaggerdocs "github.com/whxwfx/hxgoai-scaffold/docs/swagger"
)

// MountDocs 在开启时把内置 Swagger UI 挂到当前 HTTP 进程。关闭时不注册路由。
func MountDocs(engine *gin.Engine, enabled bool) {
	if engine == nil || !enabled {
		return
	}
	swaggerdocs.SwaggerInfo.Host = ""
	engine.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/swagger/index.html")
	})
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerFiles.Handler,
		ginSwagger.URL("doc.json"),
		ginSwagger.DocExpansion("list"),
		func(c *ginSwagger.Config) { c.Title = swaggerdocs.SwaggerInfo.Title },
	))
}
