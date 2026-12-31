package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type Automation struct {
	b repo.ChannelBridge

	r repo.RuleStore
	p repo.PolicyReader
}

func NewAutomation(r repo.RuleStore, p repo.PolicyReader, b repo.ChannelBridge) *Automation {
	return &Automation{b, r, p}
}

func (s *Automation) Create(ctx context.Context, a spec.AccessScope, in spec.RuleInput) (*entity.AutomationRule, error) {
	if in.OrgID == uuid.Nil || in.LineID == uuid.Nil || in.BusinessID == uuid.Nil || in.SourceID == uuid.Nil || !required(in.Name, 120) || !required(in.Title, 500) ||
		in.StartsAt.IsZero() || !in.EndsAt.After(in.StartsAt) || !in.EndsAt.After(time.Now()) || in.DelayMinutes < 0 || in.DelayMinutes > 43200 {
		return nil, invalid()
	}
	// 触发源仅允许 M13 正式版和 M12 上游修订，动作产物无法反向充当事件。
	switch in.Trigger {
	case "policy":
		if in.OpportunityID == nil || *in.OpportunityID == uuid.Nil || in.Threshold != 0 {
			return nil, invalid()
		}
	case "decline":
		if in.OpportunityID != nil || in.Threshold < 1 {
			return nil, invalid()
		}
	default:
		return nil, invalid()
	}
	switch in.Action {
	case "task":
		if in.ContactID != nil || in.Purpose != "" || in.Account != "" || in.Channel != "" {
			return nil, invalid()
		}
	case "message":
		if in.ContactID == nil || !required(in.Purpose, 100) || !required(in.Account, 80) || !messageChannel(in.Channel) {
			return nil, invalid()
		}
	default:
		return nil, invalid()
	}
	r := &entity.AutomationRule{ID: uuid.New(), OwnerID: a.ActorID, RequestID: a.RequestID, State: "draft", Version: 1, OrgID: in.OrgID, BusinessID: in.BusinessID, LineID: in.LineID, Name: in.Name, Trigger: in.Trigger, SourceID: in.SourceID, OpportunityID: in.OpportunityID, Threshold: in.Threshold, StartsAt: in.StartsAt, EndsAt: in.EndsAt, DelayMinutes: in.DelayMinutes, Action: in.Action, Title: in.Title, ContactID: in.ContactID, Purpose: in.Purpose, Channel: in.Channel, Account: in.Account}
	g, err := rulePermissions(ctx, s.p, a, r, false)
	if err != nil {
		return nil, err
	}
	return r, ecode.Wrap("CreateRule", "", s.r.Insert(ctx, g, r))
}
func (s *Automation) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.AutomationRule, error) {
	r, err := s.r.Get(ctx, a, id)
	return r, ecode.Wrap("ReadRule", "", err)
}
func (s *Automation) load(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.AutomationRule, error) {
	if !decision(in) {
		return nil, invalid()
	}
	r, err := s.Get(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if r.Version != in.Version {
		return nil, stale()
	}
	r.Version++
	return r, nil
}
func (s *Automation) Simulate(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*spec.RuleFactView, error) {
	if in.Action != "simulate" {
		return nil, invalid()
	}
	r, err := s.load(ctx, a, id, in)
	if err != nil {
		return nil, err
	}
	if r.State != "draft" && r.State != "simulated" && r.State != "paused" {
		return nil, stale()
	}
	g, err := rulePermissions(ctx, s.p, a, r, false)
	if err != nil {
		return nil, err
	}
	r.State = "simulated"
	fact, err := s.r.UpdateVersion(ctx, g, r, in.Action, in.Note)
	return fact, ecode.Wrap("SimulateRule", "", err)
}
func (s *Automation) Review(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.AutomationRule, error) {
	if in.Action != "approve" && in.Action != "reject" {
		return nil, invalid()
	}
	r, err := s.load(ctx, a, id, in)
	if err != nil {
		return nil, err
	}
	if r.State != "simulated" {
		return nil, stale()
	}
	if r.OwnerID == a.ActorID {
		return nil, denied()
	}
	g, err := rulePermissions(ctx, s.p, a, r, false)
	if err != nil {
		return nil, err
	}
	r.State = "rejected"
	if in.Action == "approve" {
		if r.Action == "message" {
			g.Review, err = pilotGrant(ctx, s.p, a, "crm.communication", "review")
			if err != nil {
				return nil, err
			}
		}
		r.State = "approved"
		r.PublisherID = &a.ActorID
	}
	_, err = s.r.UpdateVersion(ctx, g, r, in.Action, in.Note)
	return r, ecode.Wrap("PublishRule", "", err)
}
func (s *Automation) Activate(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.AutomationRule, error) {
	if in.Action != "activate" {
		return nil, invalid()
	}
	r, err := s.load(ctx, a, id, in)
	if err != nil {
		return nil, err
	}
	if r.State != "approved" || r.PublisherID == nil || !r.EndsAt.After(time.Now()) {
		return nil, stale()
	}
	if *r.PublisherID == a.ActorID {
		return nil, denied()
	}
	if r.Action == "message" && !channelEnabled(s.b, r.Account, r.Channel) {
		return nil, channelDisabled()
	}
	g, err := rulePermissions(ctx, s.p, a, r, true)
	if err != nil {
		return nil, err
	}
	r.State = "active"
	r.ExecutorID = &a.ActorID
	_, err = s.r.UpdateVersion(ctx, g, r, in.Action, in.Note)
	return r, ecode.Wrap("ActivateRule", "", err)
}
func (s *Automation) Stop(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.AutomationRule, error) {
	if in.Action != "pause" && in.Action != "disable" {
		return nil, invalid()
	}
	r, err := s.load(ctx, a, id, in)
	if err != nil {
		return nil, err
	}
	if r.State == "disabled" || r.State == "rejected" || in.Action == "pause" && r.State != "active" {
		return nil, stale()
	}
	r.State = "disabled"
	if in.Action == "pause" {
		r.State = "paused"
	}
	r.ExecutorID = nil
	_, err = s.r.UpdateVersion(ctx, spec.PilotScope{Access: a}, r, in.Action, in.Note)
	return r, ecode.Wrap("StopRule", "", err)
}
