// Package v1 按访问级别组装 /api/v1：public / authenticated / authorized / sensitive。
package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authenticated"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/public"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/sensitive"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

// V1 持有各访问级别控制器。
type V1 struct {
	SSO              *public.SSOAPI
	Profile          usecase.CurrentProfile
	Sales            *SalesRoutes
	Commerce         *CommerceRoutes
	Intelligence     *IntelligenceRoutes
	Assistant        *AssistantRoutes
	Pilot            *PilotRoutes
	Relations        *RelationRoutes
	Directory        *DirectoryRoutes
	People           *PersonRoutes
	Imports          *ImportsRoutes
	Access           usecase.Access
	Lookup           *authorized.ResponsibilityAPI
	Receipt          *authorized.ReceiptAPI
	Management       *sensitive.ResponsibilityAPI
	Catalog          *public.CatalogAPI
	AuthorizedEvents *authorized.EventsAPI
	AuthorizedTasks  *authorized.TasksAPI
}

// New 创建 V1 控制器。
func New(catalog usecase.CatalogUseCase, events usecase.EventUseCase, tasks usecase.TaskUseCase,
	access usecase.Access, lookup usecase.ResponsibilityLookup, management usecase.ResponsibilityManagement, receipt usecase.Receipt,
	directory *DirectoryRoutes, people *PersonRoutes, imports *ImportsRoutes, relations *RelationRoutes, sales *SalesRoutes, commerce *CommerceRoutes, intelligence *IntelligenceRoutes, assistant *AssistantRoutes, pilot *PilotRoutes, profile usecase.CurrentProfile, sso *public.SSOAPI) *V1 {
	return &V1{SSO: sso, Profile: profile,
		Directory: directory, People: people, Imports: imports, Relations: relations, Sales: sales, Commerce: commerce, Intelligence: intelligence, Assistant: assistant, Pilot: pilot,
		Access:           access,
		Lookup:           &authorized.ResponsibilityAPI{Lookup: lookup},
		Receipt:          &authorized.ReceiptAPI{Receipt: receipt},
		Management:       &sensitive.ResponsibilityAPI{Management: management},
		Catalog:          public.NewCatalogAPI(catalog),
		AuthorizedEvents: authorized.NewEventsAPI(events),
		AuthorizedTasks:  authorized.NewTasksAPI(tasks),
	}
}

// MountPublic 注册公开接口。
func (ctrl *V1) MountPublic(r *gin.RouterGroup) {
	if ctrl != nil {
		ctrl.SSO.Mount(r)
	}
	if ctrl != nil && ctrl.Catalog != nil {
		ctrl.Catalog.Mount(r)
	}
}

func (ctrl *V1) MountAuthenticated(r *gin.RouterGroup) {
	if ctrl != nil && ctrl.Access != nil {
		r.GET("/crm/me", middleware.Require(ctrl.Access, "", ""), authenticated.Me(ctrl.Profile))
	}
}

const responsibilities = "/crm/responsibilities"
const responsibilityObject = "crm.responsibility"

func (ctrl *V1) MountAuthorized(r *gin.RouterGroup) {
	if ctrl == nil || ctrl.Access == nil {
		return
	}
	crm := r.Group("/crm")
	ctrl.Directory.mount(crm, ctrl.Access)
	ctrl.People.mount(crm, ctrl.Access)
	ctrl.Imports.mount(crm, ctrl.Access)
	ctrl.Relations.mount(crm, ctrl.Access)
	ctrl.Sales.mount(crm, ctrl.Access)
	ctrl.Commerce.mount(crm, ctrl.Access)
	ctrl.Intelligence.mount(crm, ctrl.Access)
	ctrl.Assistant.mount(crm, ctrl.Access)
	ctrl.Pilot.mount(crm, ctrl.Access)
	if ctrl.AuthorizedEvents != nil {
		ctrl.AuthorizedEvents.Mount(r.Group("/events", middleware.Operations(ctrl.Access, "crm.events")))
	}
	if ctrl.AuthorizedTasks != nil {
		ctrl.AuthorizedTasks.Mount(r.Group("/tasks", middleware.Operations(ctrl.Access, "crm.tasks")))
	}
	if ctrl.Lookup != nil {
		r.GET(responsibilities, middleware.Require(ctrl.Access, responsibilityObject, "read"), ctrl.Lookup.List)
		r.GET(responsibilities+"/:id/history", middleware.Require(ctrl.Access, responsibilityObject, "audit"), ctrl.Lookup.History)
	}
	if ctrl.Receipt != nil {
		r.POST(responsibilities+"/:id/accept", middleware.Require(ctrl.Access, responsibilityObject, "accept"), ctrl.Receipt.Accept)
	}
}

func (ctrl *V1) MountSensitive(r *gin.RouterGroup) {
	if ctrl == nil || ctrl.Access == nil || ctrl.Management == nil {
		return
	}
	g := r.Group(responsibilities, middleware.Require(ctrl.Access, responsibilityObject, "manage"))
	g.POST("", ctrl.Management.Register)
	g.POST("/release-inactive", ctrl.Management.ReleaseInactive)
	g.POST("/:id/transfer", ctrl.Management.Transfer)
}
