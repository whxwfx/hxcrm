package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

func assistantPolicy(id uuid.UUID, action string) spec.PolicyQuery {
	q := spec.PolicyQuery{UserID: id, Object: "crm.assistant", Action: action}
	if action == "read" {
		q.Fields = []string{"id", "businessID", "lineID", "tool", "subjectID", "evidence", "profile", "action", "model", "usage", "state", "history"}
	}
	return q
}

// 每次展示和采纳都从持久化的工具类型重新授权，模型不能扩大工具集合。
func assistantPermissions(ctx context.Context, p repo.PolicyReader, a spec.AccessScope, tool string, confirm bool) (spec.AssistantScope, error) {
	g := spec.AssistantScope{Access: a}
	var err error
	g.Tool, err = salesGrant(ctx, p, assistantPolicy(a.ActorID, "use_"+tool))
	if err != nil {
		return g, err
	}
	fields := []string{"id", "orgID", "name", "status", "version"}
	if tool == "policy" || tool == "visit" {
		fields = append(fields, "address")
	}
	if tool == "contract" {
		fields = append(fields, "operations", "code", "address")
	}
	g.Directory, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.directory", Action: "read", Fields: fields})
	if err != nil {
		return g, err
	}
	if confirm || tool == "profile" || tool == "activity" || tool == "visit" {
		g.Sales, err = salesGrant(ctx, p, salesPolicy(a.ActorID, "read"))
		if err != nil {
			return g, err
		}
		g.Sales.Directory = g.Directory
	}
	switch tool {
	case "relationship":
		g.Relations, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.relationship", Action: "read", Fields: []string{"id", "from", "to", "name", "kind", "startDate", "endDate", "state", "version", "proofVersion", "evidence"}})
		if err == nil {
			g.Relations.GraphBounds = []*spec.AccessScope{&a, a.Read, g.Tool}
			g.Relations.Directory, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.directory", Action: "read", Fields: []string{"id", "name"}})
		}
	case "policy":
		g.Intel, err = salesGrant(ctx, p, intelPolicy(a.ActorID, "impact"))
		if err == nil {
			err = intelPermissions(ctx, p, g.Intel, "impact")
		}
	case "contract":
		g.Commerce, err = salesGrant(ctx, p, commercePolicy(a.ActorID, "crm.commerce", "read"))
		if err == nil {
			err = commercePermissions(ctx, p, g.Commerce, "crm.commerce", "read")
		}
	case "market":
		for _, scope := range []*spec.AccessScope{&a, a.Read, g.Tool, g.Directory} {
			if scope != nil && !scope.All && len(scope.OrgIDs) == 0 {
				return g, denied()
			}
		}
		g.Market, err = salesGrant(ctx, p, commercePolicy(a.ActorID, "crm.market", "read"))
		if err == nil {
			err = commercePermissions(ctx, p, g.Market, "crm.market", "read")
		}
	}
	if err != nil {
		return g, err
	}
	if confirm {
		g.Follow, err = salesGrant(ctx, p, salesPolicy(a.ActorID, "follow"))
		if err != nil {
			return g, err
		}
		g.Follow.Directory = g.Directory
		g.Follow.Read = g.Sales
		g.Follow.RequestID = a.RequestID
	}
	return g, nil
}
