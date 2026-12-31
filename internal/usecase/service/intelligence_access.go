package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

func intelPolicy(id uuid.UUID, action string) spec.PolicyQuery {
	q := spec.PolicyQuery{UserID: id, Object: "crm.intelligence", Action: action}
	if action == "read" {
		q.Fields = []string{"id", "orgID", "source", "license", "subscription", "event", "article", "body", "edition", "history", "actorID", "requestID", "notices"}
	}
	if action == "publish" || action == "impact" {
		q.Fields = []string{"businessID", "name", "opportunityID", "ownerID", "reason", "reviewAt", "version"}
	}
	return q
}

func intelPermissions(ctx context.Context, p repo.PolicyReader, a *spec.AccessScope, action string) error {
	if !a.All && len(a.OrgIDs) == 0 {
		return denied()
	}
	var err error
	if action != "read" {
		a.Read, err = salesGrant(ctx, p, intelPolicy(a.ActorID, "read"))
		if err != nil {
			return err
		}
		if !a.Read.All && len(a.Read.OrgIDs) == 0 {
			return denied()
		}
	}
	if action != "impact" && action != "publish" {
		return nil
	}
	a.Directory, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.directory", Action: "read", Fields: []string{"id", "orgID", "name", "address", "version"}})
	if err != nil {
		return err
	}
	a.Sales, err = salesGrant(ctx, p, salesPolicy(a.ActorID, "read"))
	if err != nil {
		return err
	}
	a.Sales.Directory = a.Directory
	return nil
}
