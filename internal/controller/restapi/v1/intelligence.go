package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type IntelligenceRoutes struct {
	IntelSources       *authorized.IntelSourcesAPI
	IntelSubscriptions *authorized.IntelSubscriptionsAPI
	IntelEvents        *authorized.IntelEventsAPI
	IntelReview        *authorized.IntelReviewAPI
	IntelInbox         *authorized.IntelInboxAPI
}

func NewIntelligenceRoutes(
	intelSources usecase.IntelSources,
	intelSubscriptions usecase.IntelSubscriptions,
	intelEvents usecase.IntelEvents,
	intelReview usecase.IntelReview,
	intelInbox usecase.IntelInbox,
) *IntelligenceRoutes {
	return &IntelligenceRoutes{
		IntelSources:       &authorized.IntelSourcesAPI{UseCase: intelSources},
		IntelSubscriptions: &authorized.IntelSubscriptionsAPI{UseCase: intelSubscriptions},
		IntelEvents:        &authorized.IntelEventsAPI{UseCase: intelEvents},
		IntelReview:        &authorized.IntelReviewAPI{UseCase: intelReview},
		IntelInbox:         &authorized.IntelInboxAPI{UseCase: intelInbox},
	}
}

func (v *IntelligenceRoutes) mount(crm *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g := crm.Group("/intelligence")
	g.GET("/sources", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelSources.List)
	g.POST("/sources", middleware.Require(access, "crm.intelligence", "configure"), authorized.SalesAudit, v.IntelSources.Create)
	g.POST("/sources/:id/disable", middleware.Require(access, "crm.intelligence", "configure"), authorized.SalesAudit, v.IntelSources.Disable)
	g.GET("/subscriptions", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelSubscriptions.List)
	g.POST("/subscriptions", middleware.Require(access, "crm.intelligence", "subscribe"), authorized.SalesAudit, v.IntelSubscriptions.Create)
	g.POST("/subscriptions/:id/cancel", middleware.Require(access, "crm.intelligence", "subscribe"), authorized.SalesAudit, v.IntelSubscriptions.Cancel)
	g.GET("/events", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelEvents.List)
	g.GET("/events/:id", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelEvents.Get)
	g.GET("/events/:id/articles", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelEvents.Articles)
	g.POST("/articles", middleware.Require(access, "crm.intelligence", "record"), authorized.SalesAudit, v.IntelEvents.Record)
	g.GET("/editions/:id/candidates", middleware.Require(access, "crm.intelligence", "publish"), authorized.SalesAudit, v.IntelReview.Candidates)
	g.POST("/editions/:id/decisions", middleware.Require(access, "crm.intelligence", "publish"), authorized.SalesAudit, v.IntelReview.Decide)
	g.GET("/editions/:id/impacts", middleware.Require(access, "crm.intelligence", "impact"), authorized.SalesAudit, v.IntelReview.List)
	g.GET("/notices", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelInbox.List)
	g.POST("/notices/:id/read", middleware.Require(access, "crm.intelligence", "read"), authorized.SalesAudit, v.IntelInbox.SetRead)
}
