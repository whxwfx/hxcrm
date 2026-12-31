package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

func pilotPolicy(user uuid.UUID, obj, action string) spec.PolicyQuery {
	q := spec.PolicyQuery{UserID: user, Object: obj, Action: action}
	if action == "read" {
		if obj == "crm.communication" {
			q.Fields = []string{"id", "orgID", "ownerID", "businessID", "personID", "contactID", "purpose", "channel", "body", "direction", "state", "receipt", "history"}
		} else {
			q.Fields = []string{"id", "orgID", "lineID", "businessID", "condition", "action", "template", "execution", "history"}
		}
	}
	return q
}

func pilotPermissions(ctx context.Context, p repo.PolicyReader, a *spec.AccessScope, obj, action string) error {
	var err error
	if action != "read" {
		a.Read, err = salesGrant(ctx, p, pilotPolicy(a.ActorID, obj, "read"))
		if err != nil {
			return err
		}
	}
	a.Directory, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.directory", Action: "read", Fields: []string{"id", "orgID", "name", "status", "affiliations"}})
	if err != nil {
		return err
	}
	if obj == "crm.communication" {
		a.Contact, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.contact", Action: "read", Fields: []string{"id", "channel", "value", "purpose", "refused", "expiresAt", "version"}})
	}
	return err
}

func pilotGrant(ctx context.Context, p repo.PolicyReader, a spec.AccessScope, obj, action string) (*spec.AccessScope, error) {
	g, err := salesGrant(ctx, p, pilotPolicy(a.ActorID, obj, action))
	if err != nil {
		return nil, err
	}
	g.RequestID = a.RequestID
	return g, pilotPermissions(ctx, p, g, obj, action)
}

func followGrant(ctx context.Context, p repo.PolicyReader, a spec.AccessScope) (*spec.AccessScope, error) {
	g, err := salesGrant(ctx, p, salesPolicy(a.ActorID, "follow"))
	if err != nil {
		return nil, err
	}
	g.RequestID = a.RequestID
	return g, salesPermissions(ctx, p, g, "follow")
}

func rulePermissions(ctx context.Context, p repo.PolicyReader, a spec.AccessScope, r *entity.AutomationRule, execute bool) (spec.PilotScope, error) {
	g := spec.PilotScope{Access: a, Rule: &a}
	var err error
	switch r.Trigger {
	case "policy":
		g.Intel, err = salesGrant(ctx, p, intelPolicy(a.ActorID, "impact"))
		if err == nil {
			err = intelPermissions(ctx, p, g.Intel, "impact")
		}
	case "decline":
		g.Metrics, err = salesGrant(ctx, p, commercePolicy(a.ActorID, "crm.metrics", "read"))
		if err == nil {
			err = commercePermissions(ctx, p, g.Metrics, "crm.metrics", "read")
		}
	default:
		return g, invalid()
	}
	if err != nil {
		return g, err
	}
	if r.Action == "message" {
		g.Comm, err = pilotGrant(ctx, p, a, "crm.communication", "reply")
		if err == nil && execute {
			g.Dispatch, err = pilotGrant(ctx, p, a, "crm.communication", "dispatch")
		}
	} else if execute {
		g.Follow, err = followGrant(ctx, p, a)
	}
	return g, err
}
