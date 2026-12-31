package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ContractEditor) Create(ctx context.Context, a spec.AccessScope, in spec.ContractInput) (uuid.UUID, error) {
	if in.QuoteID == uuid.Nil ||
		!required(in.Number, 100) ||
		!required(in.Terms, 8000) ||
		!validText(in.Outstanding, 2000) ||
		in.StartAt.IsZero() ||
		!in.EndAt.After(in.StartAt) ||
		!in.EndAt.After(time.Now()) ||
		len(in.Parties) < 2 ||
		len(in.Parties) > 30 ||
		!uniqueReferences(in.LocationIDs) {
		return uuid.Nil, invalid()
	}
	if !slices.Contains([]string{"original", "revision", "amendment", "renewal"}, in.Kind) || (in.Kind == "original") != (in.PreviousID == nil) {
		return uuid.Nil, invalid()
	}
	c := entity.Contract{
		ID:          uuid.New(),
		QuoteID:     in.QuoteID,
		PreviousID:  in.PreviousID,
		Kind:        in.Kind,
		Number:      strings.TrimSpace(in.Number),
		Terms:       in.Terms,
		StartAt:     in.StartAt,
		EndAt:       in.EndAt,
		Outstanding: in.Outstanding,
		DrafterID:   a.ActorID,
		State:       "draft",
		Version:     1,
	}
	v := spec.ContractView{Contract: c}
	seen := map[uuid.UUID]bool{}
	for _, p := range in.Parties {
		if p.BusinessID == uuid.Nil || seen[p.BusinessID] || !required(p.Role, 60) {
			return uuid.Nil, invalid()
		}
		seen[p.BusinessID] = true
		v.Parties = append(v.Parties, entity.ContractParty{ContractID: c.ID, BusinessID: p.BusinessID, Role: p.Role})
	}
	for _, id := range in.LocationIDs {
		v.Sites = append(v.Sites, entity.ContractSite{ContractID: c.ID, LocationID: id})
	}
	return c.ID, ecode.Wrap("DraftContract", "", s.db.Insert(ctx, a, &v))
}

func (s *ContractEditor) load(ctx context.Context, a spec.AccessScope, id uuid.UUID, version int64) (*spec.ContractView, error) {
	if version < 1 {
		return nil, invalid()
	}
	v, err := s.db.Get(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("LoadContract", "", err)
	}
	if v.Contract.Version != version {
		return nil, stale()
	}
	v.Contract.Version++
	return v, nil
}

func (s *ContractEditor) Act(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ContractActionInput) error {
	if !required(in.Note, 1000) || in.Outstanding != nil && !validText(*in.Outstanding, 2000) {
		return invalid()
	}
	v, err := s.load(ctx, a, id, in.Version)
	if err != nil {
		return err
	}
	c := &v.Contract
	if c.Assignment.OwnerID == nil || *c.Assignment.OwnerID != a.ActorID {
		return denied()
	}
	now := time.Now()
	switch in.Action {
	case "submit":
		if c.State != "draft" {
			return stale()
		}
		c.State = "review"
	case "activate":
		if c.State != "signed" || now.Before(c.StartAt) || !now.Before(c.EndAt) {
			return stale()
		}
		c.State = "active"
	case "expire":
		if (c.State != "active" && c.State != "signed") || now.Before(c.EndAt) {
			return stale()
		}
		c.State = "expired"
	case "terminate", "complete", "fulfill":
		if c.State != "active" && !(c.State == "signed" && in.Action == "terminate") {
			return stale()
		}
		if in.Action == "terminate" {
			c.State = "terminated"
		} else if in.Action == "complete" {
			c.State = "completed"
		}
	default:
		return invalid()
	}
	if in.Outstanding != nil {
		c.Outstanding = *in.Outstanding
	}
	return ecode.Wrap("ContractAction", "", s.db.UpdateVersion(ctx, a, v, in.Action, in.Note))
}

func (s *ContractEditor) Review(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ApprovalInput) error {
	if !required(in.Note, 1000) || (in.Decision != "approve" && in.Decision != "reject") {
		return invalid()
	}
	v, err := s.load(ctx, a, id, in.Version)
	if err != nil {
		return err
	}
	c := &v.Contract
	if c.DrafterID == a.ActorID {
		return denied()
	}
	if c.State != "review" {
		return stale()
	}
	c.ReviewerID = &a.ActorID
	c.State = "approved"
	if in.Decision == "reject" {
		c.State = "rejected"
	}
	return ecode.Wrap("ReviewContract", "", s.db.UpdateVersion(ctx, a, v, in.Decision, in.Note))
}

func (s *ContractEditor) Sign(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.SignInput) error {
	v, err := s.load(ctx, a, id, in.Version)
	if err != nil {
		return err
	}
	c := &v.Contract
	if c.State != "approved" {
		return stale()
	}
	if len(in.Signatures) != len(v.Parties) {
		return invalid()
	}
	evidence := map[uuid.UUID]string{}
	for _, x := range in.Signatures {
		if !required(x.Evidence, 1000) {
			return invalid()
		}
		evidence[x.BusinessID] = x.Evidence
	}
	for i, p := range v.Parties {
		if evidence[p.BusinessID] == "" {
			return invalid()
		}
		v.Parties[i].Signature = evidence[p.BusinessID]
	}
	now := time.Now()
	c.SignedAt = &now
	c.State = "signed"
	return ecode.Wrap("SignContract", "", s.db.UpdateVersion(ctx, a, v, "sign", ""))
}
