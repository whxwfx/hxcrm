package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type AssistantRoutes struct{ api *authorized.AssistantAPI }

func NewAssistantRoutes(a usecase.AssistantAnalysis, r usecase.AdviceReview) *AssistantRoutes {
	return &AssistantRoutes{api: &authorized.AssistantAPI{Analysis: a, Review: r}}
}
func (v *AssistantRoutes) mount(crm *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g := crm.Group("/assistant")
	g.POST("/context", middleware.Require(access, "crm.assistant", "read"), authorized.SalesAudit, v.api.Preview)
	g.POST("/suggestions", middleware.Require(access, "crm.assistant", "generate"), authorized.SalesAudit, v.api.Generate)
	g.GET("/suggestions/:id", middleware.Require(access, "crm.assistant", "read"), authorized.SalesAudit, v.api.Get)
	g.POST("/suggestions/:id/manual", middleware.Require(access, "crm.assistant", "generate"), authorized.SalesAudit, v.api.Manual)
	g.POST("/suggestions/:id/decisions", middleware.Require(access, "crm.assistant", "decide"), authorized.SalesAudit, v.api.Decide)
	g.GET("/usage", middleware.Require(access, "crm.assistant", "usage"), authorized.SalesAudit, v.api.Usage)

}
