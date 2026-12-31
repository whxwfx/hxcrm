package authorized

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

// RecordRelationAccess 在鉴权后记录操作与异常。禁止把原始参数、名称及证据正文写入日志。
func RecordRelationAccess(c *gin.Context) {
	a := middleware.Scope(c)
	c.Next()
	attrs := []slog.Attr{slog.String("actor_id", a.ActorID.String()), slog.String("request_id", a.RequestID),
		slog.String("route", c.FullPath()), slog.String("method", c.Request.Method), slog.Int("status", c.Writer.Status())}
	if c.Writer.Status() == http.StatusOK {
		if id := c.Param("id"); id != "" {
			attrs = append(attrs, slog.String("resource_id", id))
		}
		if result, ok := c.Get("relation_path"); ok {
			attrs = append(attrs, slog.Any("path_result", result))
		}
	}
	slog.LogAttrs(c.Request.Context(), slog.LevelInfo, "CRM relation access", attrs...)
}

func queryNode(c *gin.Context, prefix string) (spec.NodeRef, bool) {
	kind, raw := c.Query(prefix+"Type"), c.Query(prefix+"ID")
	if kind == "" && raw == "" {
		return spec.NodeRef{}, true
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil || kind == "" {
		badInput(c)
		return spec.NodeRef{}, false
	}
	return spec.NodeRef{Type: kind, ID: id}, true
}

func relationFilter(c *gin.Context) (spec.RelationFilter, bool) {
	day, ok := queryDay(c)
	if !ok {
		return spec.RelationFilter{}, false
	}
	f := spec.RelationFilter{On: day}
	for k, dst := range map[string]**time.Time{"asOf": &f.AsOf, "discoveredBy": &f.DiscoveredBy} {
		if s := c.Query(k); s != "" {
			value, err := time.Parse(time.RFC3339, s)
			if err != nil {
				badInput(c)
				return f, false
			}
			*dst = &value
		}
	}
	return f, true
}

type BrandLookupAPI struct{ UseCase usecase.BrandLookup }
type BrandEditorAPI struct{ UseCase usecase.BrandEditor }
type RelationLookupAPI struct{ UseCase usecase.RelationLookup }
type RelationEditorAPI struct{ UseCase usecase.RelationEditor }
type RelationReviewAPI struct{ UseCase usecase.RelationReview }
type PathLookupAPI struct{ UseCase usecase.PathLookup }

// @Summary 按名称查询品牌
// @Tags M05 品牌与关系
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param search query string false "名称关键字"
// @Success 200 {object} response.Response[response.ListPage[response.Brand]]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/brands [get]
func (api *BrandLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.List(ctx, a, spec.DirectoryQuery{PageQuery: page, Search: c.Query("search")})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toBrand))
}

// @Summary 查询品牌档案
// @Tags M05 品牌与关系
// @Security Bearer
// @Param id path string true "关系或品牌 UUID"
// @Success 200 {object} response.Response[response.Brand]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/brands/{id} [get]
func (api *BrandLookupAPI) Get(c *gin.Context) {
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
	response.SuccessWithData(c, "ok", toBrand(out))
}

// @Summary 创建品牌
// @Tags M05 品牌与关系
// @Security Bearer
// @Accept json
// @Param body body request.Brand true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/brands [post]
func (api *BrandEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.Brand
	if !request.Bind(c, &in) {
		return
	}

	out, err := api.UseCase.Create(ctx, a, in.OrgID, in.Name)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 分页查询品牌参与或商业关系
// @Tags M05 品牌与关系
// @Security Bearer
// @Param page query int false "页码"
// @Param pageSize query int false "每页最多 100 条"
// @Param on query string false "有效日 YYYY-MM-DD，默认全部期间"
// @Param asOf query string false "按记录时间回放，RFC3339"
// @Param discoveredBy query string false "按证据发现时间及核实操作时间回放，RFC3339"
// @Param nodeType query string false "节点类型 business/person/brand"
// @Param nodeID query string false "节点 UUID"
// @Param kind query string false "关系类型" Enums(holder,operator,franchise,license,equity,control,association)
// @Param state query string false "核实状态" Enums(pending,verified,rejected)
// @Success 200 {object} response.Response[response.ListPage[response.Relation]]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relations [get]
func (api *RelationLookupAPI) List(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	f, ok := relationFilter(c)
	if !ok {
		return
	}
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return
	}
	node, ok := queryNode(c, "node")
	if !ok {
		return
	}
	out, err := api.UseCase.List(ctx, a, spec.RelationQuery{PageQuery: page, RelationFilter: f, Node: node, Kind: c.Query("kind"), State: c.Query("state")})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.MapResult(out, toRelation))
}

// @Summary 回看关系、证据与核实记录
// @Tags M05 品牌与关系
// @Security Bearer
// @Param id path string true "关系或品牌 UUID"
// @Param on query string false "有效日 YYYY-MM-DD，默认全部期间"
// @Param asOf query string false "按记录时间回放，RFC3339"
// @Param discoveredBy query string false "按证据发现时间及核实操作时间回放，RFC3339"
// @Success 200 {object} response.Response[response.RelationView]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relations/{id} [get]
func (api *RelationLookupAPI) Get(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}

	f, ok := relationFilter(c)
	if !ok {
		return
	}
	out, err := api.UseCase.Get(ctx, a, id, f)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.RelationView{Relation: toRelation(out.Relation), Changes: project(out.Changes, toRelationChange)})
}

// @Summary 登记待核关系及首份证据
// @Tags M05 品牌与关系
// @Security Bearer
// @Accept json
// @Param body body request.CreateRelation true "请求参数"
// @Success 200 {object} response.Response[response.ResourceID]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relations [post]
func (api *RelationEditorAPI) Create(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.CreateRelation
	if !request.Bind(c, &in) {
		return
	}

	start, end, ok := parsePeriod(c, in.StartDate, in.EndDate)
	if !ok {
		return
	}
	out, err := api.UseCase.Create(ctx, a, spec.RelationInput{From: spec.NodeRef(in.From), To: spec.NodeRef(in.To), Kind: in.Kind, RatioBPS: in.RatioBPS, ParticipationScope: in.ParticipationScope, StartDate: start, EndDate: end, Evidence: evidenceInput(in.Evidence)})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithData(c, "ok", response.ResourceID{ID: out})
}

// @Summary 为同一事实追加证据
// @Tags M05 品牌与关系
// @Security Bearer
// @Accept json
// @Param id path string true "关系或品牌 UUID"
// @Param body body request.AddRelationEvidence true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relations/{id}/evidence [post]
func (api *RelationEditorAPI) AddEvidence(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.AddRelationEvidence
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.AddEvidence(ctx, a, id, in.Version, evidenceInput(in.Evidence))
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 核实关系并采信直接证据或驳回
// @Tags M05 品牌与关系
// @Security Bearer
// @Accept json
// @Param id path string true "关系或品牌 UUID"
// @Param body body request.ReviewRelation true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relations/{id}/review [post]
func (api *RelationReviewAPI) Review(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.ReviewRelation
	if !request.Bind(c, &in) {
		return
	}

	err := api.UseCase.Review(ctx, a, id, spec.RelationReviewInput{Version: in.Version, Decision: in.Decision, ProofVersion: in.ProofVersion, Note: in.Note})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 结束关系并保留原期间
// @Tags M05 品牌与关系
// @Security Bearer
// @Accept json
// @Param id path string true "关系或品牌 UUID"
// @Param body body request.EndRelation true "请求参数"
// @Success 200 {object} response.Response[any]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relations/{id}/end [post]
func (api *RelationEditorAPI) End(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)
	id, ok := request.ParseID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var in request.EndRelation
	if !request.Bind(c, &in) {
		return
	}

	day, err := time.Parse(time.DateOnly, in.EndDate)
	if err != nil {
		badInput(c)
		return
	}
	err = api.UseCase.End(ctx, a, id, in.Version, day, in.Note)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, "ok")
}

// @Summary 查询可见的已核实关系、最短路径和共同股东
// @Tags M05 品牌与关系
// @Security Bearer
// @Param on query string false "有效日 YYYY-MM-DD，默认今天 UTC"
// @Param asOf query string false "按记录时间回放，RFC3339"
// @Param discoveredBy query string false "按证据发现时间及核实操作时间回放，RFC3339"
// @Param fromType query string true "起点类型 business/person/brand"
// @Param fromID query string true "起点 UUID"
// @Param toType query string false "终点类型"
// @Param toID query string false "终点 UUID"
// @Param depth query int false "层数，默认 3" minimum(1) maximum(3)
// @Param nodeLimit query int false "节点上限，默认 100" minimum(2) maximum(100)
// @Success 200 {object} response.Response[response.PathView]
// @Failure 400,401,403,404,409,413,500,503 {object} response.Response[any]
// @Router /api/v1/crm/relation-paths [get]
func (api *PathLookupAPI) Explore(c *gin.Context) {
	ctx, a := c.Request.Context(), middleware.Scope(c)

	f, ok := relationFilter(c)
	if !ok {
		return
	}
	from, ok := queryNode(c, "from")
	if !ok {
		return
	}
	to, ok := queryNode(c, "to")
	if !ok {
		return
	}
	depth, err := strconv.Atoi(c.DefaultQuery("depth", "3"))
	if err != nil {
		badInput(c)
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("nodeLimit", "100"))
	if err != nil {
		badInput(c)
		return
	}
	out, err := api.UseCase.Explore(ctx, a, spec.PathQuery{RelationFilter: f, From: from, To: to, Depth: depth, NodeLimit: limit})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Set("relation_path", gin.H{"from": from, "to": to, "on": f.On, "asOf": f.AsOf, "discoveredBy": f.DiscoveredBy,
		"depth": depth, "nodeLimit": limit, "nodes": len(out.Nodes), "edges": len(out.Edges), "path": out.Path, "truncated": out.Truncated})
	response.SuccessWithData(c, "ok", toPath(out))
}
