package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type RelationRoutes struct {
	BrandLookup    *authorized.BrandLookupAPI
	BrandEditor    *authorized.BrandEditorAPI
	RelationLookup *authorized.RelationLookupAPI
	RelationEditor *authorized.RelationEditorAPI
	RelationReview *authorized.RelationReviewAPI
	PathLookup     *authorized.PathLookupAPI
}

func NewRelationRoutes(brandLookup usecase.BrandLookup, brandEditor usecase.BrandEditor, relationLookup usecase.RelationLookup, relationEditor usecase.RelationEditor, relationReview usecase.RelationReview, pathLookup usecase.PathLookup) *RelationRoutes {
	return &RelationRoutes{
		BrandLookup:    &authorized.BrandLookupAPI{UseCase: brandLookup},
		BrandEditor:    &authorized.BrandEditorAPI{UseCase: brandEditor},
		RelationLookup: &authorized.RelationLookupAPI{UseCase: relationLookup},
		RelationEditor: &authorized.RelationEditorAPI{UseCase: relationEditor},
		RelationReview: &authorized.RelationReviewAPI{UseCase: relationReview},
		PathLookup:     &authorized.PathLookupAPI{UseCase: pathLookup},
	}
}

func (v *RelationRoutes) mount(g *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g.GET("/brands", middleware.Require(access, "crm.relationship", "read"), authorized.RecordRelationAccess, v.BrandLookup.List)
	g.GET("/brands/:id", middleware.Require(access, "crm.relationship", "read"), authorized.RecordRelationAccess, v.BrandLookup.Get)
	g.POST("/brands", middleware.Require(access, "crm.relationship", "write"), authorized.RecordRelationAccess, v.BrandEditor.Create)
	g.GET("/relations", middleware.Require(access, "crm.relationship", "read"), authorized.RecordRelationAccess, v.RelationLookup.List)
	g.GET("/relations/:id", middleware.Require(access, "crm.relationship", "read"), authorized.RecordRelationAccess, v.RelationLookup.Get)
	g.POST("/relations", middleware.Require(access, "crm.relationship", "write"), authorized.RecordRelationAccess, v.RelationEditor.Create)
	g.POST("/relations/:id/evidence", middleware.Require(access, "crm.relationship", "write"), authorized.RecordRelationAccess, v.RelationEditor.AddEvidence)
	g.POST("/relations/:id/review", middleware.Require(access, "crm.relationship", "verify"), authorized.RecordRelationAccess, v.RelationReview.Review)
	g.POST("/relations/:id/end", middleware.Require(access, "crm.relationship", "write"), authorized.RecordRelationAccess, v.RelationEditor.End)
	g.GET("/relation-paths", middleware.Require(access, "crm.relationship", "read"), authorized.RecordRelationAccess, v.PathLookup.Explore)
}
