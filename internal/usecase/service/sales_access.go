package service

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

func salesPolicy(id uuid.UUID, action string) spec.PolicyQuery {
	q := spec.PolicyQuery{UserID: id, Object: "crm.sales", Action: action}
	if action == "read" {
		q.Fields = []string{"id", "businessID", "line", "source", "owner", "members", "lead", "opportunity", "forecast", "customer", "evidence", "activity", "participants", "tasks", "notices", "history"}
	}
	if action == "attachment" {
		q.Fields = []string{"attachment"}
	}
	return q
}
func salesGrant(ctx context.Context, p repo.PolicyReader, q spec.PolicyQuery) (*spec.AccessScope, error) {
	v, err := p.GetPolicy(ctx, q)
	if err != nil {
		return nil, ecode.Wrap("SalesPolicy", "", err)
	}
	a := &spec.AccessScope{ActorID: q.UserID, All: slices.Contains(v.Scopes, "all"), Self: slices.Contains(v.Scopes, "self")}
	if slices.Contains(v.Scopes, "org") || slices.Contains(v.Scopes, "org_tree") {
		a.OrgIDs = v.OrgIDs
	}
	if !v.Allowed || !a.All && !a.Self && len(a.OrgIDs) == 0 {
		return nil, denied()
	}
	return a, nil
}

func salesPermissions(ctx context.Context, p repo.PolicyReader, a *spec.AccessScope, action string) error {
	var err error
	if action != "read" {
		a.Read, err = salesGrant(ctx, p, salesPolicy(a.ActorID, "read"))
		if err != nil {
			return err
		}
	}
	a.Directory, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.directory", Action: "read", Fields: []string{"id"}})
	if err != nil {
		return err
	}
	if action == "read" || action == "follow" {
		// 联系方式权限可单独撤销。未获得授权时仍可处理普通拜访和承诺。
		a.Contact, err = salesGrant(ctx, p, spec.PolicyQuery{UserID: a.ActorID, Object: "crm.contact", Action: "read", Fields: []string{"id", "purpose", "refused", "expiresAt"}})
		if err != nil && ecode.CodeOf(err) != ecode.ErrCodeForbidden {
			return err
		}
	}
	return nil
}

func activeRecipient(ctx context.Context, users repo.UserStatusReader, id uuid.UUID) error {
	if id == uuid.Nil {
		return invalid()
	}
	ok, err := users.IsActive(ctx, id)
	if err != nil {
		return ecode.Wrap("SalesRecipient", "", err)
	}
	if !ok {
		return ecode.E("SalesRecipient", ecode.ErrCodeOwnerInactive, "", nil)
	}
	return nil
}

func (s *SalesCollaboration) Set(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.CollaborationInput) error {
	if in.Version < 1 || in.UserID == uuid.Nil {
		return invalid()
	}
	if !in.Remove {
		if err := activeRecipient(ctx, s.users, in.UserID); err != nil {
			return err
		}
	}
	return ecode.Wrap("SetSalesMember", "", s.members.SetMember(ctx, a, id, in))
}
