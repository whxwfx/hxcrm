package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type DirectoryRoutes struct {
	BusinessLookup *authorized.BusinessLookupAPI
	BusinessEditor *authorized.BusinessEditorAPI
	LocationLookup *authorized.LocationLookupAPI
	LocationEditor *authorized.LocationEditorAPI
}

func NewDirectoryRoutes(businessLookup usecase.BusinessLookup, businessEditor usecase.BusinessEditor, locationLookup usecase.LocationLookup, locationEditor usecase.LocationEditor) *DirectoryRoutes {
	return &DirectoryRoutes{
		BusinessLookup: &authorized.BusinessLookupAPI{UseCase: businessLookup},
		BusinessEditor: &authorized.BusinessEditorAPI{UseCase: businessEditor},
		LocationLookup: &authorized.LocationLookupAPI{UseCase: locationLookup},
		LocationEditor: &authorized.LocationEditorAPI{UseCase: locationEditor},
	}
}

func (v *DirectoryRoutes) mount(g *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g.GET("/businesses", middleware.Require(access, "crm.directory", "read"), v.BusinessLookup.List)
	g.GET("/businesses/:id", middleware.Require(access, "crm.directory", "read"), v.BusinessLookup.Get)
	g.GET("/locations", middleware.Require(access, "crm.directory", "read"), v.LocationLookup.List)
	g.GET("/locations/:id", middleware.Require(access, "crm.directory", "read"), v.LocationLookup.Get)
	g.POST("/businesses", middleware.Require(access, "crm.directory", "write"), v.BusinessEditor.Create)
	g.PATCH("/businesses/:id", middleware.Require(access, "crm.directory", "write"), v.BusinessEditor.Edit)
	g.POST("/businesses/:id/qualifications", middleware.Require(access, "crm.directory", "write"), v.BusinessEditor.Qualify)
	g.POST("/locations", middleware.Require(access, "crm.directory", "write"), v.LocationEditor.Create)
	g.POST("/locations/:id/operations", middleware.Require(access, "crm.directory", "write"), v.LocationEditor.Open)
	g.POST("/operations/:id/end", middleware.Require(access, "crm.directory", "write"), v.LocationEditor.End)
}

type PersonRoutes struct {
	PersonLookup  *authorized.PersonLookupAPI
	PersonEditor  *authorized.PersonEditorAPI
	ContactLookup *authorized.ContactLookupAPI
	ContactEditor *authorized.ContactEditorAPI
}

func NewPersonRoutes(personLookup usecase.PersonLookup, personEditor usecase.PersonEditor, contactLookup usecase.ContactLookup, contactEditor usecase.ContactEditor) *PersonRoutes {
	return &PersonRoutes{
		PersonLookup:  &authorized.PersonLookupAPI{UseCase: personLookup},
		PersonEditor:  &authorized.PersonEditorAPI{UseCase: personEditor},
		ContactLookup: &authorized.ContactLookupAPI{UseCase: contactLookup},
		ContactEditor: &authorized.ContactEditorAPI{UseCase: contactEditor},
	}
}

func (v *PersonRoutes) mount(g *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g.GET("/people", middleware.Require(access, "crm.directory", "read"), v.PersonLookup.List)
	g.GET("/people/:id", middleware.Require(access, "crm.directory", "read"), v.PersonLookup.Get)
	g.POST("/people", middleware.Require(access, "crm.directory", "write"), v.PersonEditor.Create)
	g.POST("/people/:id/affiliations", middleware.Require(access, "crm.directory", "write"), v.PersonEditor.Join)
	g.POST("/affiliations/:id/end", middleware.Require(access, "crm.directory", "write"), v.PersonEditor.Leave)
	g.POST("/affiliations/:id/roles", middleware.Require(access, "crm.directory", "write"), v.PersonEditor.AssignRole)
	g.GET("/people/:id/contacts", middleware.Require(access, "crm.contact", "read"), v.ContactLookup.List)
	g.POST("/people/:id/contacts", middleware.Require(access, "crm.contact", "write"), v.ContactEditor.Create)
	g.PUT("/contacts/:id/preference", middleware.Require(access, "crm.contact", "write"), v.ContactEditor.Preference)
}

type ImportsRoutes struct {
	SourceSetup      *authorized.SourceSetupAPI
	ImportLookup     *authorized.ImportLookupAPI
	ImportSubmission *authorized.ImportSubmissionAPI
	ImportReview     *authorized.ImportReviewAPI
	ImportRecovery   *authorized.ImportRecoveryAPI
}

func NewImportsRoutes(sourceSetup usecase.SourceSetup, importLookup usecase.ImportLookup, importSubmission usecase.ImportSubmission, importReview usecase.ImportReview, importRecovery usecase.ImportRecovery) *ImportsRoutes {
	return &ImportsRoutes{
		SourceSetup:      &authorized.SourceSetupAPI{UseCase: sourceSetup},
		ImportLookup:     &authorized.ImportLookupAPI{UseCase: importLookup},
		ImportSubmission: &authorized.ImportSubmissionAPI{UseCase: importSubmission},
		ImportReview:     &authorized.ImportReviewAPI{UseCase: importReview},
		ImportRecovery:   &authorized.ImportRecoveryAPI{UseCase: importRecovery},
	}
}

func (v *ImportsRoutes) mount(g *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g.POST("/import-sources", middleware.Require(access, "crm.import", "configure"), v.SourceSetup.Create)
	g.GET("/import-sources", middleware.Require(access, "crm.import", "read"), v.ImportLookup.Sources)
	g.GET("/imports", middleware.Require(access, "crm.import", "read"), v.ImportLookup.Batches)
	g.GET("/imports/:id", middleware.Require(access, "crm.import", "read"), v.ImportLookup.Batch)
	g.GET("/imports/:id/rows", middleware.Require(access, "crm.import", "read"), v.ImportLookup.Rows)
	g.POST("/imports/preview", middleware.Require(access, "crm.import", "preview"), v.ImportSubmission.Preview)
	g.POST("/imports/preview-csv", middleware.Require(access, "crm.import", "preview"), v.ImportSubmission.PreviewCSV)
	g.POST("/imports/:id/commit", middleware.Require(access, "crm.import", "commit"), v.ImportSubmission.Commit)
	g.POST("/imports/:id/cancel", middleware.Require(access, "crm.import", "commit"), v.ImportSubmission.Cancel)
	g.POST("/imports/:id/review", middleware.Require(access, "crm.import", "review"), v.ImportReview.Review)
	g.GET("/imports/:id/rollback-impact", middleware.Require(access, "crm.import", "rollback"), v.ImportRecovery.Impact)
	g.POST("/imports/:id/rollback", middleware.Require(access, "crm.import", "rollback"), v.ImportRecovery.Rollback)
}
