package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type RuleExecution struct {
	b repo.ChannelBridge

	r repo.RuleStore
	p repo.PolicyReader
}

func NewRuleExecution(r repo.RuleStore, p repo.PolicyReader, b repo.ChannelBridge) *RuleExecution {
	return &RuleExecution{b, r, p}
}

func (s *RuleExecution) Run(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.RuleRun, error) {
	r, err := s.r.Get(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("RunRule", "", err)
	}
	if r.State != "active" {
		return nil, stale()
	}
	if r.ExecutorID == nil || *r.ExecutorID != a.ActorID {
		return nil, denied()
	}
	if r.Action == "message" && !channelEnabled(s.b, r.Account, r.Channel) {
		return nil, channelDisabled()
	}
	g, err := rulePermissions(ctx, s.p, a, r, true)
	if err != nil {
		return nil, err
	}
	run := &entity.RuleRun{ID: uuid.New(), RuleID: r.ID, ActorID: a.ActorID, BusinessID: r.BusinessID, RequestID: a.RequestID, Version: 1, Action: r.Action}
	out, err := s.r.InsertRun(ctx, g, r, run)
	return out, ecode.Wrap("RunRule", "", err)
}
func (s *RuleExecution) Runs(ctx context.Context, a spec.AccessScope, id uuid.UUID) ([]entity.RuleRun, error) {
	rows, err := s.r.Runs(ctx, a, id)
	return rows, ecode.Wrap("ListRuns", "", err)
}
func (s *RuleExecution) Compensate(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.RuleRun, error) {
	if !decision(in) || in.Action != "compensate" {
		return nil, invalid()
	}
	v, err := s.r.GetRun(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("ReadRun", "", err)
	}
	if v.ActorID != a.ActorID {
		return nil, denied()
	}
	if v.Version != in.Version || v.State != "created" && v.State != "queued" {
		return nil, stale()
	}
	g := spec.PilotScope{Access: a}
	if v.TaskID != nil {
		g.Follow, err = followGrant(ctx, s.p, a)
	} else {
		g.Comm, err = pilotGrant(ctx, s.p, a, "crm.communication", "stop")
	}
	if err != nil {
		return nil, err
	}
	v.Version++
	v.State = "compensated"
	return v, ecode.Wrap("Compensate", "", s.r.UpdateRun(ctx, g, v, in.Note))
}
