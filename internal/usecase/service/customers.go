package service

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *CustomerLookup) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.Result[entity.Customer], error) {
	list, err := s.customers.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListCustomers", "", err)
}
func (s *CustomerLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.CustomerView, error) {
	v, err := s.customers.Get(ctx, a, id)
	return v, ecode.Wrap("GetCustomer", "", err)
}

func customerProof(kind, evidence string) bool {
	return (kind == "historical" || kind == "effective" || kind == "exception") && required(evidence, 1000)
}
func (s *CustomerEditor) proofAccess(ctx context.Context, a *spec.AccessScope, kind string) error {
	if kind != "effective" {
		return nil
	}
	grant, err := salesGrant(ctx, s.policies, commercePolicy(a.ActorID, "crm.commerce", "read"))
	if err != nil {
		return err
	}
	if err = commercePermissions(ctx, s.policies, grant, "crm.commerce", "read"); err != nil {
		return err
	}
	a.Commerce = grant
	return nil
}

func (s *CustomerEditor) Create(ctx context.Context, a spec.AccessScope, in spec.CustomerInput) (uuid.UUID, error) {
	if !customerProof(in.ProofType, in.Evidence) || !required(in.Tier, 50) || in.BusinessID == uuid.Nil || in.LineID == uuid.Nil {
		return uuid.Nil, invalid()
	}
	if err := s.proofAccess(ctx, &a, in.ProofType); err != nil {
		return uuid.Nil, err
	}
	if err := activeRecipient(ctx, s.users, in.OwnerID); err != nil {
		return uuid.Nil, err
	}
	c := entity.Customer{ID: uuid.New(), BusinessID: in.BusinessID, Tier: in.Tier, Version: 1, State: "active", Assignment: entity.Responsibility{OwnerID: &in.OwnerID}}
	line := entity.CustomerLine{CustomerID: c.ID, LineID: in.LineID, State: "active", ProofType: in.ProofType, Evidence: in.Evidence}
	return c.ID, ecode.Wrap("VerifyCustomer", "", s.customers.Insert(ctx, a, &c, &line))
}
func (s *CustomerEditor) Act(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.CustomerActionInput) error {
	if in.Version < 1 || !required(in.Note, 500) {
		return invalid()
	}
	v, err := s.customers.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("CustomerChange", "", err)
	}
	c := v.Customer
	if c.Version != in.Version {
		return stale()
	}
	var line *entity.CustomerLine
	if in.Action == "tier" {
		if !required(in.Tier, 50) {
			return invalid()
		}
		c.Tier = in.Tier
	} else {
		if in.LineID == nil || *in.LineID == uuid.Nil {
			return invalid()
		}
		for i := range v.Lines {
			if v.Lines[i].LineID == *in.LineID {
				line = &v.Lines[i]
			}
		}
		switch in.Action {
		case "verify":
			if line != nil && line.State != "ended" {
				return stale()
			}
			if !customerProof(in.ProofType, in.Evidence) {
				return invalid()
			}
			if err := s.proofAccess(ctx, &a, in.ProofType); err != nil {
				return err
			}
			line = &entity.CustomerLine{CustomerID: id, LineID: *in.LineID, State: "active", ProofType: in.ProofType, Evidence: in.Evidence}
			c.State = "active"
		case "pause", "resume", "end":
			if line == nil || line.State == "ended" {
				return stale()
			}
			if in.Action == "end" {
				line.State = "ended"
				if !slices.ContainsFunc(v.Lines, func(l entity.CustomerLine) bool { return l.State != "ended" }) {
					c.State = "historical"
				}
			} else if in.Action == "pause" && line.State == "active" {
				line.State = "paused"
			} else if in.Action == "resume" && line.State == "paused" {
				line.State = "active"
			} else {
				return stale()
			}
		default:
			return invalid()
		}
	}
	c.Version++
	return ecode.Wrap("CustomerChange", "", s.customers.UpdateVersion(ctx, a, c, line, in.Action, in.Note))
}
