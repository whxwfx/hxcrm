package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type SalesRoutes struct {
	LineCatalog         *authorized.LineCatalogAPI
	LeadLookup          *authorized.LeadLookupAPI
	LeadEditor          *authorized.LeadEditorAPI
	OpportunityLookup   *authorized.OpportunityLookupAPI
	OpportunityCreation *authorized.OpportunityCreationAPI
	OpportunityEditor   *authorized.OpportunityEditorAPI
	CustomerLookup      *authorized.CustomerLookupAPI
	CustomerEditor      *authorized.CustomerEditorAPI
	SalesCollaboration  *authorized.SalesCollaborationAPI
	ActivityLookup      *authorized.ActivityLookupAPI
	ActivityEditor      *authorized.ActivityEditorAPI
	AttachmentAccess    *authorized.AttachmentAccessAPI
	SalesTaskLookup     *authorized.SalesTaskLookupAPI
	SalesTaskEditor     *authorized.SalesTaskEditorAPI
	Workbench           *authorized.WorkbenchAPI
	Inbox               *authorized.InboxAPI
}

func NewSalesRoutes(
	lineCatalog usecase.LineCatalog,
	leadLookup usecase.LeadLookup,
	leadEditor usecase.LeadEditor,
	opportunityLookup usecase.OpportunityLookup,
	opportunityCreation usecase.OpportunityCreation,
	opportunityEditor usecase.OpportunityEditor,
	customerLookup usecase.CustomerLookup,
	customerEditor usecase.CustomerEditor,
	salesCollaboration usecase.SalesCollaboration,
	activityLookup usecase.ActivityLookup,
	activityEditor usecase.ActivityEditor,
	attachmentAccess usecase.AttachmentAccess,
	salesTaskLookup usecase.SalesTaskLookup,
	salesTaskEditor usecase.SalesTaskEditor,
	workbench usecase.Workbench,
	inbox usecase.Inbox,
) *SalesRoutes {
	return &SalesRoutes{
		LineCatalog:         &authorized.LineCatalogAPI{UseCase: lineCatalog},
		LeadLookup:          &authorized.LeadLookupAPI{UseCase: leadLookup},
		LeadEditor:          &authorized.LeadEditorAPI{UseCase: leadEditor},
		OpportunityLookup:   &authorized.OpportunityLookupAPI{UseCase: opportunityLookup},
		OpportunityCreation: &authorized.OpportunityCreationAPI{UseCase: opportunityCreation},
		OpportunityEditor:   &authorized.OpportunityEditorAPI{UseCase: opportunityEditor},
		CustomerLookup:      &authorized.CustomerLookupAPI{UseCase: customerLookup},
		CustomerEditor:      &authorized.CustomerEditorAPI{UseCase: customerEditor},
		SalesCollaboration:  &authorized.SalesCollaborationAPI{UseCase: salesCollaboration},
		ActivityLookup:      &authorized.ActivityLookupAPI{UseCase: activityLookup},
		ActivityEditor:      &authorized.ActivityEditorAPI{UseCase: activityEditor},
		AttachmentAccess:    &authorized.AttachmentAccessAPI{UseCase: attachmentAccess},
		SalesTaskLookup:     &authorized.SalesTaskLookupAPI{UseCase: salesTaskLookup},
		SalesTaskEditor:     &authorized.SalesTaskEditorAPI{UseCase: salesTaskEditor},
		Workbench:           &authorized.WorkbenchAPI{UseCase: workbench},
		Inbox:               &authorized.InboxAPI{UseCase: inbox},
	}
}

func (v *SalesRoutes) mount(g *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g.GET("/sales-lines", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.LineCatalog.List)
	g.POST("/sales-lines", middleware.Require(access, "crm.sales", "allocate"), authorized.SalesAudit, v.LineCatalog.Create)
	g.GET("/leads", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.LeadLookup.List)
	g.GET("/leads/:id", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.LeadLookup.Get)
	g.POST("/leads", middleware.Require(access, "crm.sales", "write"), authorized.SalesAudit, v.LeadEditor.Create)
	g.POST("/leads/:id/actions", middleware.Require(access, "crm.sales", "write"), authorized.SalesAudit, v.LeadEditor.Act)
	g.POST("/leads/:id/allocation", middleware.Require(access, "crm.sales", "allocate"), authorized.SalesAudit, v.LeadEditor.Allocate)
	g.POST("/leads/:id/convert", middleware.Require(access, "crm.sales", "write"), authorized.SalesAudit, v.OpportunityCreation.Convert)
	g.GET("/opportunities", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.OpportunityLookup.List)
	g.GET("/opportunities/:id", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.OpportunityLookup.Get)
	g.POST("/opportunities", middleware.Require(access, "crm.sales", "write"), authorized.SalesAudit, v.OpportunityCreation.Create)
	g.POST("/opportunities/:id/restart", middleware.Require(access, "crm.sales", "write"), authorized.SalesAudit, v.OpportunityCreation.Restart)
	g.POST("/opportunities/:id/actions", middleware.Require(access, "crm.sales", "write"), authorized.SalesAudit, v.OpportunityEditor.Act)
	g.POST("/opportunities/:id/win", middleware.Require(access, "crm.sales", "certify"), authorized.SalesAudit, v.OpportunityEditor.Win)
	g.GET("/activities", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.ActivityLookup.List)
	g.GET("/activities/:id", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.ActivityLookup.Get)
	g.POST("/activities", middleware.Require(access, "crm.sales", "follow"), authorized.SalesAudit, v.ActivityEditor.Create)
	g.POST("/activities/:id/attachments", middleware.Require(access, "crm.sales", "attachment"), authorized.SalesAudit, v.AttachmentAccess.Add)
	g.GET("/attachments/:id", middleware.Require(access, "crm.sales", "attachment"), authorized.SalesAudit, v.AttachmentAccess.Get)
	g.GET("/actions", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.SalesTaskLookup.List)
	g.GET("/actions/:id", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.SalesTaskLookup.Get)
	g.POST("/actions", middleware.Require(access, "crm.sales", "follow"), authorized.SalesAudit, v.SalesTaskEditor.Create)
	g.POST("/actions/:id/status", middleware.Require(access, "crm.sales", "follow"), authorized.SalesAudit, v.SalesTaskEditor.Act)
	g.GET("/customers", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.CustomerLookup.List)
	g.GET("/customers/:id", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.CustomerLookup.Get)
	g.POST("/customers", middleware.Require(access, "crm.sales", "certify"), authorized.SalesAudit, v.CustomerEditor.Create)
	g.POST("/customers/:id/actions", middleware.Require(access, "crm.sales", "certify"), authorized.SalesAudit, v.CustomerEditor.Act)
	g.POST("/responsibilities/:id/members", middleware.Require(access, "crm.sales", "allocate"), authorized.SalesAudit, v.SalesCollaboration.Set)
	g.GET("/workbench", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.Workbench.Get)
	g.GET("/reminder-settings", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.Workbench.Settings)
	g.PUT("/reminder-settings", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.Workbench.Configure)
	g.GET("/inbox", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.Inbox.List)
	g.GET("/inbox/:id/target", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.Inbox.Open)
	g.POST("/inbox/:id/read", middleware.Require(access, "crm.sales", "read"), authorized.SalesAudit, v.Inbox.Read)
}
