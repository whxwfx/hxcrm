package service

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

func commercePolicy(id uuid.UUID, object, action string) spec.PolicyQuery {
	q := spec.PolicyQuery{UserID: id, Object: object, Action: action}
	if action == "read" || action == "export" {
		switch object {
		case "crm.commerce":
			q.Fields = []string{"id", "orgID", "businessID", "lineID", "product", "quote", "price", "contract", "terms", "parties", "signatures", "sites", "cooperation", "members", "history", "outstanding", "owner", "evidence"}
		case "crm.metrics":
			q.Fields = []string{"id", "orgID", "businessID", "lineID", "source", "permission", "binding", "externalID", "period", "value", "revision", "evidence", "history"}
		case "crm.market":
			q.Fields = []string{"id", "orgID", "lineID", "region", "definition", "period", "targets", "coordinates", "summary", "rows", "comparison"}
		}
	}
	return q
}

func commercePermissions(ctx context.Context, p repo.PolicyReader, a *spec.AccessScope, object, action string) error {
	var err error
	if action != "read" {
		a.Read, err = salesGrant(ctx, p, commercePolicy(a.ActorID, object, "read"))
		if err != nil {
			return err
		}
	}
	a.Directory, err = salesGrant(ctx, p, spec.PolicyQuery{
		UserID: a.ActorID,
		Object: "crm.directory",
		Action: "read",
		Fields: []string{"id", "orgID", "name", "code", "address", "operations"},
	})
	if err != nil {
		return err
	}
	if object != "crm.metrics" {
		a.Sales, err = salesGrant(ctx, p, salesPolicy(a.ActorID, "read"))
		if err != nil {
			return err
		}
		a.Sales.Directory = a.Directory
	}
	if object == "crm.market" {
		a.Commerce, err = salesGrant(ctx, p, commercePolicy(a.ActorID, "crm.commerce", "read"))
		if err != nil {
			return err
		}
		a.Relations, err = salesGrant(ctx, p, spec.PolicyQuery{
			UserID: a.ActorID,
			Object: "crm.relationship",
			Action: "read",
			Fields: []string{"id", "from", "to", "kind", "state", "startDate", "endDate"},
		})
		if err != nil {
			return err
		}
		a.Metrics, err = salesGrant(ctx, p, commercePolicy(a.ActorID, "crm.metrics", "read"))
		if err != nil && ecode.CodeOf(err) != ecode.ErrCodeForbidden {
			return err
		}
	}
	// 组织级来源和统计不允许通过个人授权推断全量数据。
	if object != "crm.commerce" {
		for _, v := range []*spec.AccessScope{a, a.Read, a.Directory, a.Sales, a.Commerce, a.Relations} {
			if v != nil && !v.All && len(v.OrgIDs) == 0 {
				return denied()
			}
		}
	}
	return nil
}

func orgGrant(org uuid.UUID, grants ...*spec.AccessScope) bool {
	for _, g := range grants {
		if g != nil && !g.All && !slices.Contains(g.OrgIDs, org) {
			return false
		}
	}
	return org != uuid.Nil
}
