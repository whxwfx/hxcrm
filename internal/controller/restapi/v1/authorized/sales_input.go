package authorized

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/request"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// 日志不包含会议正文、联系方式、凭证和附件内容。
func SalesAudit(c *gin.Context) {
	a := middleware.Scope(c)
	c.Next()
	attrs := []slog.Attr{slog.String("actor_id", a.ActorID.String()), slog.String("request_id", a.RequestID), slog.String("route", c.FullPath()), slog.String("method", c.Request.Method), slog.Int("status", c.Writer.Status())}
	if id, err := uuid.Parse(c.Param("id")); err == nil && c.Writer.Status() == 200 {
		attrs = append(attrs, slog.String("resource_id", id.String()))
	}
	slog.LogAttrs(c.Request.Context(), slog.LevelInfo, "CRM sales", attrs...)
}
func salesQuery(c *gin.Context, allowed ...string) (spec.SalesQuery, bool) {
	page, err := request.PageFromValues(c.Query("page"), c.Query("pageSize"))
	if err != nil {
		badInput(c)
		return spec.SalesQuery{}, false
	}
	q := spec.SalesQuery{PageQuery: page}
	ids := map[string]**uuid.UUID{"businessID": &q.BusinessID, "lineID": &q.LineID, "customerID": &q.CustomerID, "opportunityID": &q.OpportunityID, "activityID": &q.ActivityID, "ownerID": &q.OwnerID}
	for _, k := range allowed {
		raw := c.Query(k)
		if raw == "" {
			continue
		}
		if ptr, ok := ids[k]; ok {
			id, err := uuid.Parse(raw)
			if err != nil || id == uuid.Nil {
				badInput(c)
				return q, false
			}
			*ptr = &id
			continue
		}
		switch k {
		case "kind":
			q.Kind = raw
		case "state":
			q.State = raw
		case "stage":
			q.Stage = raw
		case "overdue":
			q.Overdue, err = strconv.ParseBool(raw)
			if err != nil {
				badInput(c)
				return q, false
			}
		case "from", "until":
			t, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				badInput(c)
				return q, false
			}
			if k == "from" {
				q.From = &t
			} else {
				q.Until = &t
			}
		}
	}
	if q.From != nil && q.Until != nil && !q.From.Before(*q.Until) {
		badInput(c)
		return q, false
	}
	return q, true
}
