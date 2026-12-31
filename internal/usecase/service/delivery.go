package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type Delivery struct {
	c repo.CommunicationStore
	p repo.PolicyReader
	b repo.ChannelBridge
	r repo.RuleStore
}

func NewDelivery(c repo.CommunicationStore, p repo.PolicyReader, b repo.ChannelBridge, r repo.RuleStore) *Delivery {
	return &Delivery{c, p, b, r}
}

func channelEnabled(b repo.ChannelBridge, account, channel string) bool {
	cfg := b.Settings()
	return cfg.Account != "" && cfg.Account == account && slices.Contains(cfg.Channels, channel)
}
func channelDisabled() error { return ecode.E("ChannelDisabled", ecode.ErrCodePrecondition, "", nil) }
func (s *Delivery) Send(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.Communication, error) {
	if !decision(in) || in.Action != "send" && in.Action != "retry" {
		return nil, invalid()
	}
	v, err := s.c.Get(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("Delivery", "", err)
	}
	if v.OwnerID != a.ActorID {
		return nil, denied()
	}
	if v.Version != in.Version || v.Attempts >= 3 || v.DueAt.After(time.Now()) || !(v.State == "queued" && in.Action == "send" || v.State == "failed" && in.Action == "retry") {
		return nil, stale()
	}
	if !channelEnabled(s.b, v.Account, v.Channel) {
		return nil, channelDisabled()
	}
	action := "reply"
	if v.Channel == "phone" {
		action = "dial"
	} else if v.ReviewedBy == nil {
		return nil, denied()
	}
	grant, err := pilotGrant(ctx, s.p, a, "crm.communication", action)
	if err != nil {
		return nil, err
	}
	g := spec.PilotScope{Access: a, Comm: grant}
	if v.RuleID != nil {
		exec, err := pilotGrant(ctx, s.p, a, "crm.automation", "execute")
		if err != nil {
			return nil, err
		}
		r, err := s.r.Get(ctx, *exec, *v.RuleID)
		if err != nil {
			return nil, ecode.Wrap("DispatchRule", "", err)
		}
		g, err = rulePermissions(ctx, s.p, *exec, r, true)
		if err != nil {
			return nil, err
		}
		g.Access = a
	}
	// 先提交未知状态。进程中断、超时和回执落库失败均禁止再次发送。
	payload, err := s.c.Reserve(ctx, g, v)
	if err != nil {
		return nil, ecode.Wrap("ReserveDelivery", "", err)
	}
	return s.finish(ctx, a, v, s.b.Send(ctx, *payload), in)
}
func (s *Delivery) Reconcile(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.Communication, error) {
	if !decision(in) || in.Action != "reconcile" {
		return nil, invalid()
	}
	v, err := s.c.Get(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("Receipt", "", err)
	}
	if v.State != "unknown" || v.Version != in.Version || !channelEnabled(s.b, v.Account, v.Channel) {
		return nil, stale()
	}
	return s.finish(ctx, a, v, s.b.Lookup(ctx, id), in)
}
func (s *Delivery) finish(ctx context.Context, a spec.AccessScope, v *entity.Communication, reply spec.DeliveryView, in spec.PilotDecisionInput) (*entity.Communication, error) {
	v.State = "unknown"
	switch reply.State {
	case "sent":
		if required(reply.Receipt, 160) {
			v.State = "sent"
			v.Receipt = reply.Receipt
		}
	case "failed":
		v.State = "failed"
	}
	v.Version++
	v.Result = v.State
	return v, ecode.Wrap("Receipt", "", s.c.UpdateVersion(ctx, a, v, in.Action, in.Note))
}
