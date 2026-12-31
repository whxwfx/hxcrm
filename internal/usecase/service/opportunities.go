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

func (s *OpportunityLookup) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.Result[entity.Opportunity], error) {
	list, err := s.opps.List(ctx, a, q)
	return spec.Paginate(list, &q.PageQuery), ecode.Wrap("ListOpportunities", "", err)
}
func (s *OpportunityLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.OpportunityView, error) {
	v, err := s.opps.Get(ctx, a, id)
	return v, ecode.Wrap("GetOpportunity", "", err)
}
func (s *OpportunityCreation) Create(ctx context.Context, a spec.AccessScope, in spec.OpportunityInput) (uuid.UUID, error) {
	return s.insert(ctx, a, in, nil, nil)
}
func (s *OpportunityCreation) Convert(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ConvertInput) (uuid.UUID, error) {
	if in.Version < 1 {
		return uuid.Nil, invalid()
	}
	v, err := s.leads.Get(ctx, a, id)
	if err != nil {
		return uuid.Nil, ecode.Wrap("ConvertLead", "", err)
	}
	l := v.Lead
	if l.OwnerID == nil || *l.OwnerID != a.ActorID {
		return uuid.Nil, denied()
	}
	if v.OpportunityID != nil {
		return *v.OpportunityID, nil
	}
	if l.Version != in.Version || l.State != "assessing" {
		return uuid.Nil, stale()
	}
	return s.insert(ctx, a, spec.OpportunityInput{BusinessID: l.BusinessID, LineID: l.LineID, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep}, &l, nil)
}
func opportunityParticipant(v *spec.OpportunityView, user uuid.UUID) bool {
	r := v.Opportunity.Assignment
	return r.Status == entity.Assigned && (r.OwnerID != nil && *r.OwnerID == user || slices.Contains(v.Members, user))
}

func (s *OpportunityCreation) Restart(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ConvertInput) (uuid.UUID, error) {
	v, err := s.opps.Get(ctx, a, id)
	if err != nil {
		return uuid.Nil, ecode.Wrap("Restart", "", err)
	}
	o := v.Opportunity
	if !opportunityParticipant(v, a.ActorID) {
		return uuid.Nil, denied()
	}
	if o.Version != in.Version || o.State != "lost" {
		return uuid.Nil, stale()
	}
	return s.insert(ctx, a, spec.OpportunityInput{BusinessID: o.BusinessID, LineID: o.LineID, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep}, nil, &o)
}
func (s *OpportunityCreation) insert(ctx context.Context, a spec.AccessScope, in spec.OpportunityInput, lead *entity.SalesLead, prior *entity.Opportunity) (uuid.UUID, error) {
	if in.BusinessID == uuid.Nil || in.LineID == uuid.Nil || !required(in.Needs, 1000) || !validText(in.DecisionChain, 1000) || !required(in.NextStep, 500) {
		return uuid.Nil, invalid()
	}
	line, err := s.lines.Get(ctx, a, in.LineID)
	if err != nil {
		return uuid.Nil, ecode.Wrap("OpportunityLine", "", err)
	}
	o := entity.Opportunity{ID: uuid.New(), BusinessID: in.BusinessID, LineID: line.ID, Needs: in.Needs, DecisionChain: in.DecisionChain, NextStep: in.NextStep, Stage: line.Stages[0], State: "active", Version: 1}
	if lead != nil {
		o.LeadID = &lead.ID
	}
	if prior != nil {
		o.PreviousID = &prior.ID
	}
	id, err := s.opps.Insert(ctx, a, &o, lead)
	return id, ecode.Wrap("InsertOpportunity", "", err)
}
func (s *OpportunityEditor) Act(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.OpportunityActionInput) error {
	if in.Version < 1 || !validText(in.Note, 1000) || !validText(in.NextStep, 500) {
		return invalid()
	}
	v, err := s.opps.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("ChangeOpportunity", "", err)
	}
	o := v.Opportunity
	if !opportunityParticipant(v, a.ActorID) {
		return denied()
	}
	if o.Version != in.Version || o.State == "won" || o.State == "lost" || o.State == "paused" && in.Action != "resume" && in.Action != "lose" {
		return stale()
	}
	switch in.Action {
	case "confirm":
		if !required(in.Needs, 1000) || !required(in.DecisionChain, 1000) {
			return invalid()
		}
		o.Needs, o.DecisionChain = in.Needs, in.DecisionChain
	case "advance":
		line, err := s.lines.Get(ctx, a, o.LineID)
		if err != nil {
			return ecode.Wrap("StageTemplate", "", err)
		}
		step := slices.Index(line.Stages, in.Stage) - slices.Index(line.Stages, o.Stage)
		if step <= 0 || step > 1 && !required(in.Note, 1000) || !required(o.DecisionChain, 1000) || !required(in.NextStep, 500) {
			return invalid()
		}
		o.Stage = in.Stage
	case "forecast":
		if in.Probability == nil || *in.Probability < 0 || *in.Probability > 100 || in.AmountCents == nil || *in.AmountCents < 0 || in.ExpectedAt == nil || in.ExpectedAt.IsZero() {
			return invalid()
		}
		o.AmountCents, o.Probability, o.ExpectedAt = *in.AmountCents, *in.Probability, in.ExpectedAt
	case "pause":
		if !required(in.Note, 1000) || in.ReviewAt == nil || !in.ReviewAt.After(time.Now()) {
			return invalid()
		}
		o.State, o.Reason, o.ReviewAt = "paused", in.Note, in.ReviewAt
	case "resume":
		if o.State != "paused" || !required(in.NextStep, 500) {
			return invalid()
		}
		o.State, o.Reason, o.ReviewAt = "active", "", nil
	case "lose":
		if !required(in.Note, 1000) {
			return invalid()
		}
		o.State, o.Reason, o.ReviewAt = "lost", in.Note, nil
	default:
		return invalid()
	}
	if strings.TrimSpace(in.NextStep) != "" {
		o.NextStep = in.NextStep
	}
	o.Version++
	return ecode.Wrap("ChangeOpportunity", "", s.opps.UpdateVersion(ctx, a, o, in.Action, in.Note))
}
func (s *OpportunityEditor) Win(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.WinInput) error {
	if !required(in.Evidence, 1000) || !required(in.Conditions, 1000) || in.Version < 1 {
		return invalid()
	}
	v, err := s.opps.Get(ctx, a, id)
	if err != nil {
		return ecode.Wrap("Win", "", err)
	}
	o := v.Opportunity
	if o.Version != in.Version || o.Stage != "signing" || o.State != "active" {
		return stale()
	}
	o.State, o.Evidence, o.Reason = "won", in.Evidence, in.Conditions
	o.Version++
	return ecode.Wrap("Win", "", s.opps.UpdateVersion(ctx, a, o, "win", in.Conditions))
}
