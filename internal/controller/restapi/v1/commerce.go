package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type CommerceRoutes struct {
	ProductCatalog    *authorized.ProductCatalogAPI
	QuoteBook         *authorized.QuoteBookAPI
	ContractLookup    *authorized.ContractLookupAPI
	ContractEditor    *authorized.ContractEditorAPI
	CooperationLookup *authorized.CooperationLookupAPI
	CooperationEditor *authorized.CooperationEditorAPI
	MetricSources     *authorized.MetricSourcesAPI
	MetricSync        *authorized.MetricSyncAPI
	MarketAnalysis    *authorized.MarketAnalysisAPI
}

func NewCommerceRoutes(
	productCatalog usecase.ProductCatalog,
	quoteBook usecase.QuoteBook,
	contractLookup usecase.ContractLookup,
	contractEditor usecase.ContractEditor,
	cooperationLookup usecase.CooperationLookup,
	cooperationEditor usecase.CooperationEditor,
	metricSources usecase.MetricSources,
	metricSync usecase.MetricSync,
	marketAnalysis usecase.MarketAnalysis,
) *CommerceRoutes {
	return &CommerceRoutes{
		ProductCatalog:    &authorized.ProductCatalogAPI{UseCase: productCatalog},
		QuoteBook:         &authorized.QuoteBookAPI{UseCase: quoteBook},
		ContractLookup:    &authorized.ContractLookupAPI{UseCase: contractLookup},
		ContractEditor:    &authorized.ContractEditorAPI{UseCase: contractEditor},
		CooperationLookup: &authorized.CooperationLookupAPI{UseCase: cooperationLookup},
		CooperationEditor: &authorized.CooperationEditorAPI{UseCase: cooperationEditor},
		MetricSources:     &authorized.MetricSourcesAPI{UseCase: metricSources},
		MetricSync:        &authorized.MetricSyncAPI{UseCase: metricSync},
		MarketAnalysis:    &authorized.MarketAnalysisAPI{UseCase: marketAnalysis},
	}
}

func (v *CommerceRoutes) mount(g *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	g.GET("/products", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.ProductCatalog.List)
	g.POST("/products", middleware.Require(access, "crm.commerce", "configure"), authorized.SalesAudit, v.ProductCatalog.Create)
	g.GET("/quotes", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.QuoteBook.List)
	g.GET("/quotes/:id", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.QuoteBook.Get)
	g.POST("/quotes", middleware.Require(access, "crm.commerce", "draft"), authorized.SalesAudit, v.QuoteBook.Create)
	g.GET("/contracts", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.ContractLookup.List)
	g.GET("/contracts/:id", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.ContractLookup.Get)
	g.POST("/contracts", middleware.Require(access, "crm.commerce", "draft"), authorized.SalesAudit, v.ContractEditor.Create)
	g.POST("/contracts/:id/actions", middleware.Require(access, "crm.commerce", "draft"), authorized.SalesAudit, v.ContractEditor.Act)
	g.POST("/contracts/:id/reviews", middleware.Require(access, "crm.commerce", "approve"), authorized.SalesAudit, v.ContractEditor.Review)
	g.POST("/contracts/:id/signatures", middleware.Require(access, "crm.commerce", "sign"), authorized.SalesAudit, v.ContractEditor.Sign)
	g.GET("/cooperations", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.CooperationLookup.List)
	g.GET("/cooperations/:id", middleware.Require(access, "crm.commerce", "read"), authorized.SalesAudit, v.CooperationLookup.Get)
	g.POST("/cooperations", middleware.Require(access, "crm.commerce", "operate"), authorized.SalesAudit, v.CooperationEditor.Create)
	g.POST("/cooperations/:id/actions", middleware.Require(access, "crm.commerce", "operate"), authorized.SalesAudit, v.CooperationEditor.Act)
	g.POST("/cooperations/:id/members", middleware.Require(access, "crm.commerce", "team"), authorized.SalesAudit, v.CooperationEditor.Team)
	g.GET("/metric-sources", middleware.Require(access, "crm.metrics", "read"), authorized.SalesAudit, v.MetricSources.List)
	g.POST("/metric-sources", middleware.Require(access, "crm.metrics", "configure"), authorized.SalesAudit, v.MetricSources.Create)
	g.POST("/metric-sources/:id/bindings", middleware.Require(access, "crm.metrics", "configure"), authorized.SalesAudit, v.MetricSources.Bind)
	g.GET("/metric-sources/:id/bindings", middleware.Require(access, "crm.metrics", "read"), authorized.SalesAudit, v.MetricSources.Bindings)
	g.POST("/metric-sources/:id/events", middleware.Require(access, "crm.metrics", "sync"), authorized.SalesAudit, v.MetricSync.Sync)
	g.GET("/metric-sources/:id/events", middleware.Require(access, "crm.metrics", "read"), authorized.SalesAudit, v.MetricSync.List)
	g.POST("/metric-sources/:id/reconcile", middleware.Require(access, "crm.metrics", "reconcile"), authorized.SalesAudit, v.MetricSync.Reconcile)
	g.GET("/market-snapshots", middleware.Require(access, "crm.market", "read"), authorized.SalesAudit, v.MarketAnalysis.List)
	g.POST("/market-snapshots", middleware.Require(access, "crm.market", "define"), authorized.SalesAudit, v.MarketAnalysis.Create)
	g.GET("/market-snapshots/:id", middleware.Require(access, "crm.market", "read"), authorized.SalesAudit, v.MarketAnalysis.Get)
	g.GET("/market-snapshots/:id/export", middleware.Require(access, "crm.market", "export"), authorized.SalesAudit, v.MarketAnalysis.Export)
}
