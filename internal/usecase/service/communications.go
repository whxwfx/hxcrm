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

type Communications struct {
	b repo.ChannelBridge
	c repo.CommunicationStore
}

func NewCommunications(c repo.CommunicationStore, b repo.ChannelBridge) *Communications {
	return &Communications{b, c}
}

func messageChannel(ch string) bool            { return ch == "sms" || ch == "email" || ch == "wechat" }
func decision(in spec.PilotDecisionInput) bool { return in.Version > 0 && required(in.Note, 500) }
func (s *Communications) Identify(ctx context.Context, a spec.AccessScope, in spec.CallerInput) ([]spec.CallerView, error) {
	if !required(in.Value, 200) || !required(in.Purpose, 100) {
		return nil, invalid()
	}
	rows, err := s.c.Candidates(ctx, a, in)
	return rows, ecode.Wrap("IdentifyCaller", "", err)
}
func (s *Communications) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.Communication, error) {
	v, err := s.c.Get(ctx, a, id)
	return v, ecode.Wrap("ReadSession", "", err)
}
func (s *Communications) List(ctx context.Context, a spec.AccessScope) ([]entity.Communication, error) {
	v, err := s.c.List(ctx, a)
	return v, ecode.Wrap("ListSessions", "", err)
}
func (s *Communications) Receive(ctx context.Context, a spec.AccessScope, in spec.CommunicationInput) (*entity.Communication, error) {
	if in.ParentID != nil || in.DueAt.After(time.Now()) || in.Channel == "phone" && in.Body != "" || in.Channel != "phone" && !required(in.Body, 4000) {
		return nil, invalid()
	}
	return s.create(ctx, a, in, "received")
}
func (s *Communications) Dial(ctx context.Context, a spec.AccessScope, in spec.CommunicationInput) (*entity.Communication, error) {
	if in.ParentID != nil || in.Channel != "phone" || in.Body != "" {
		return nil, invalid()
	}
	return s.create(ctx, a, in, "queued")
}
func (s *Communications) Reply(ctx context.Context, a spec.AccessScope, in spec.CommunicationInput) (*entity.Communication, error) {
	if in.ParentID == nil || !messageChannel(in.Channel) || !required(in.Body, 4000) {
		return nil, invalid()
	}
	return s.create(ctx, a, in, "draft")
}
func (s *Communications) create(ctx context.Context, a spec.AccessScope, in spec.CommunicationInput, state string) (*entity.Communication, error) {
	if in.BusinessID == uuid.Nil || in.ContactID == uuid.Nil || !required(in.Purpose, 100) || !required(in.Account, 80) || !required(in.ExternalID, 160) || in.DueAt.IsZero() || in.Channel != "phone" && !messageChannel(in.Channel) {
		return nil, invalid()
	}
	if state == "queued" && !channelEnabled(s.b, in.Account, in.Channel) {
		return nil, channelDisabled()
	}
	v := &entity.Communication{ID: uuid.New(), OwnerID: a.ActorID, BusinessID: in.BusinessID, ContactID: in.ContactID, Purpose: in.Purpose, Channel: in.Channel, Account: in.Account, ExternalID: in.ExternalID, Body: in.Body, ParentID: in.ParentID, DueAt: in.DueAt.UTC().Truncate(time.Microsecond), State: state, Direction: "outbound", Version: 1, RequestID: a.RequestID}
	if state == "received" {
		v.Direction = "inbound"
	}
	return v, ecode.Wrap("InsertSession", "", s.c.Insert(ctx, a, v))
}
func (s *Communications) Review(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.Communication, error) {
	if !decision(in) || in.Action != "approve" && in.Action != "reject" {
		return nil, invalid()
	}
	v, err := s.Get(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if v.State != "draft" || v.Version != in.Version {
		return nil, stale()
	}
	if v.OwnerID == a.ActorID {
		return nil, denied()
	}
	v.Version++
	v.ReviewedBy = &a.ActorID
	v.State = "rejected"
	if in.Action == "approve" {
		if !channelEnabled(s.b, v.Account, v.Channel) {
			return nil, channelDisabled()
		}
		v.State = "queued"
	}
	return v, ecode.Wrap("ReviewReply", "", s.c.UpdateVersion(ctx, a, v, in.Action, in.Note))
}
func (s *Communications) Stop(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PilotDecisionInput) (*entity.Communication, error) {
	if !decision(in) || in.Action != "cancel" && in.Action != "takeover" {
		return nil, invalid()
	}
	v, err := s.Get(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if v.Version != in.Version || !slices.Contains([]string{"draft", "queued", "failed"}, v.State) {
		return nil, stale()
	}
	v.Version++
	v.State = "cancelled"
	v.Result = in.Action
	return v, ecode.Wrap("StopSession", "", s.c.UpdateVersion(ctx, a, v, in.Action, in.Note))
}
