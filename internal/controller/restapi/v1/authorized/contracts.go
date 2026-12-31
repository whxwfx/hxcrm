package authorized

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type ProductCatalogAPI struct{ UseCase usecase.ProductCatalog }

// @Summary 查询产品目录
// @Tags M10 报价与合同
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param lineID query string false "业务 ID"
// @Success 200 {object} response.Response[response.ListPage[response.Product]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/products [get]
func (api *ProductCatalogAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "lineID")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, LineID: query.LineID}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toProduct))
}

// @Summary 配置产品和目录价
// @Tags M10 报价与合同
// @Security Bearer
// @Accept json
// @Param body body request.ProductInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/products [post]
func (api *ProductCatalogAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.ProductInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.ProductInput{
		OrgID:      in.OrgID,
		LineID:     in.LineID,
		Name:       in.Name,
		Unit:       in.Unit,
		Currency:   in.Currency,
		PriceCents: in.PriceCents,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type QuoteBookAPI struct{ UseCase usecase.QuoteBook }

// @Summary 查询报价版本
// @Tags M10 报价与合同
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "主体 ID"
// @Param lineID query string false "业务 ID"
// @Success 200 {object} response.Response[response.ListPage[response.Quote]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/quotes [get]
func (api *QuoteBookAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "businessID", "lineID")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, BusinessID: query.BusinessID, LineID: query.LineID}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toQuote))
}

// @Summary 查看报价及价格明细
// @Tags M10 报价与合同
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.QuoteView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/quotes/{id} [get]
func (api *QuoteBookAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Get(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toQuoteView(*out))
}

// @Summary 生成不可覆盖的报价版本
// @Tags M10 报价与合同
// @Security Bearer
// @Accept json
// @Param body body request.QuoteInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/quotes [post]
func (api *QuoteBookAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.QuoteInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.QuoteInput{
		BusinessID:    in.BusinessID,
		LineID:        in.LineID,
		OpportunityID: in.OpportunityID,
		PreviousID:    in.PreviousID,
		ValidUntil:    in.ValidUntil,
		Note:          in.Note,
		Items:         project(in.Items, func(x request.QuoteItemInput) spec.QuoteItemInput { return spec.QuoteItemInput(x) }),
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

type ContractLookupAPI struct{ UseCase usecase.ContractLookup }

// @Summary 查询合同
// @Tags M10 报价与合同
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param businessID query string false "主体 ID"
// @Param lineID query string false "业务 ID"
// @Param state query string false "状态"
// @Success 200 {object} response.Response[response.ListPage[response.Contract]]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/contracts [get]
func (api *ContractLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	query, ok := salesQuery(c, "businessID", "lineID", "state")
	if !ok {
		return
	}
	q := spec.CommerceQuery{PageQuery: query.PageQuery, BusinessID: query.BusinessID, LineID: query.LineID, State: query.State}
	out, err := api.UseCase.List(ctx, a, q)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toContract))
}

// @Summary 查看签约方、门店及审批履约历史
// @Tags M10 报价与合同
// @Security Bearer
// @Param id path string true "资源 ID"
// @Success 200 {object} response.Response[response.ContractView]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/contracts/{id} [get]
func (api *ContractLookupAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Get(ctx, a, id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", toContractView(*out))
}

type ContractEditorAPI struct{ UseCase usecase.ContractEditor }

// @Summary 起草合同、修订、补充协议或续约
// @Tags M10 报价与合同
// @Security Bearer
// @Accept json
// @Param body body request.ContractInput true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/contracts [post]
func (api *ContractEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.ContractInput
	if !request.Bind(c, &in) {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.ContractInput{
		QuoteID:     in.QuoteID,
		PreviousID:  in.PreviousID,
		Kind:        in.Kind,
		Number:      in.Number,
		Terms:       in.Terms,
		Outstanding: in.Outstanding,
		StartAt:     in.StartAt,
		EndAt:       in.EndAt,
		Parties:     project(in.Parties, func(x request.PartyInput) spec.PartyInput { return spec.PartyInput(x) }),
		LocationIDs: in.LocationIDs,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 提交审批、生效、登记履约或结案
// @Tags M10 报价与合同
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.ContractActionInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/contracts/{id}/actions [post]
func (api *ContractEditorAPI) Act(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.ContractActionInput
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Act(ctx, a, id, spec.ContractActionInput{Version: in.Version, Action: in.Action, Note: in.Note, Outstanding: in.Outstanding})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 审批或驳回他人起草的合同
// @Tags M10 报价与合同
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.ApprovalInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/contracts/{id}/reviews [post]
func (api *ContractEditorAPI) Review(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.ApprovalInput
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Review(ctx, a, id, spec.ApprovalInput{Version: in.Version, Decision: in.Decision, Note: in.Note})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 核验各方签署凭据并冻结合同
// @Tags M10 报价与合同
// @Security Bearer
// @Param id path string true "资源 ID"
// @Accept json
// @Param body body request.SignInput true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,412,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/contracts/{id}/signatures [post]
func (api *ContractEditorAPI) Sign(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var in request.SignInput
	if !request.Bind(c, &in) {
		return
	}
	err := api.UseCase.Sign(ctx, a, id, spec.SignInput{Version: in.Version, Signatures: project(in.Signatures, func(x request.SignatureInput) spec.SignatureInput { return spec.SignatureInput(x) })})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}
