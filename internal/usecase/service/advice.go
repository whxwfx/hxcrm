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
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type AdviceReview struct {
	facts    repo.AssistantFacts
	policies repo.PolicyReader
	advice   repo.AdviceStore
}

func NewAdviceReview(f repo.AssistantFacts, p repo.PolicyReader, d repo.AdviceStore) *AdviceReview {
	return &AdviceReview{f, p, d}
}

func (s *AdviceReview) load(ctx context.Context, a spec.AccessScope, id uuid.UUID, confirm bool) (*entity.Advice, spec.AssistantScope, error) {
	v, err := s.advice.Get(ctx, a, id)
	if err != nil {
		return nil, spec.AssistantScope{}, ecode.Wrap("ReadAdvice", "", err)
	}
	g, err := assistantPermissions(ctx, s.policies, a, v.Tool, confirm)
	if err != nil {
		return nil, g, err
	}
	in := spec.AssistantInput{Tool: v.Tool, BusinessID: v.BusinessID, LineID: v.LineID, SubjectID: v.SubjectID, OpportunityID: v.OpportunityID}
	fresh, err := s.facts.Load(ctx, g, in, v.Path)
	if err != nil {
		return nil, g, ecode.Wrap("RecheckAdvice", "", err)
	}
	changed := fresh.OrgID != v.OrgID || !slices.Equal(v.Facts, fresh.Facts)
	if changed || ((v.State == "manual" || v.State == "pending") && time.Since(v.CreatedAt) >= 24*time.Hour) {
		if v.TaskID == nil {
			v.State = "expired"
		}
		v.Title, v.Kind, v.Note = "", "", ""
		v.Refs, v.Facts = nil, nil
	}
	return v, g, nil
}
func (s *AdviceReview) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.Advice, error) {
	v, _, err := s.load(ctx, a, id, false)
	return v, err
}

func (s *AdviceReview) Manual(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ManualAdviceInput) (*entity.Advice, error) {
	if in.Version < 1 || !required(in.Title, 500) || (in.Kind != "todo" && in.Kind != "visit") {
		return nil, invalid()
	}
	v, g, err := s.load(ctx, a, id, false)
	if err != nil {
		return nil, err
	}
	if v.Version != in.Version || v.State != "manual" {
		return nil, stale()
	}
	if !validRefs(v.Facts, in.Refs) || ((v.Tool == "policy" || v.Tool == "relationship") && len(in.Refs) != len(v.Facts)-1) {
		return nil, invalid()
	}
	v.Manual, v.Title, v.Kind, v.Refs, v.State = true, strings.TrimSpace(in.Title), in.Kind, in.Refs, "pending"
	v.Version++
	return v, ecode.Wrap("ManualAdvice", "", s.advice.UpdateVersion(ctx, g, v, nil))
}

func (s *AdviceReview) Decide(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.AdviceDecisionInput) (*entity.Advice, error) {
	if in.Version < 1 || !required(in.Note, 500) || (in.Action == "confirm") != (in.DueAt != nil) {
		return nil, invalid()
	}
	v, g, err := s.load(ctx, a, id, in.Action == "confirm")
	if err != nil {
		return nil, err
	}
	if v.Version != in.Version {
		return nil, stale()
	}
	now := time.Now().UTC()
	var task *entity.SalesTask
	switch in.Action {
	case "confirm":
		if v.State != "pending" || !validRefs(v.Facts, v.Refs) {
			return nil, stale()
		}
		if !in.DueAt.After(now) {
			return nil, invalid()
		}
		task = &entity.SalesTask{ID: uuid.New(), BusinessID: v.BusinessID, Title: v.Title, Kind: v.Kind, DueAt: *in.DueAt, RemindAt: *in.DueAt, State: "open", Version: 1}
		if v.Tool == "activity" {
			task.ActivityID = &v.SubjectID
		}
		v.State = "confirmed"
	case "reject":
		if v.State != "manual" && v.State != "pending" {
			return nil, stale()
		}
		v.State = "rejected"
	case "invalidate":
		if v.State != "confirmed" {
			return nil, stale()
		}
		v.State = "invalidated"
	default:
		return nil, invalid()
	}
	v.DecidedBy, v.DecidedAt, v.Note = &a.ActorID, &now, strings.TrimSpace(in.Note)
	v.Version++
	return v, ecode.Wrap("DecideAdvice", "", s.advice.UpdateVersion(ctx, g, v, task))
}

func (s *AdviceReview) Usage(ctx context.Context, a spec.AccessScope, line uuid.UUID) (*spec.AdviceUsageView, error) {
	if line == uuid.Nil {
		return nil, invalid()
	}
	v, err := s.advice.Usage(ctx, a, line)
	if err != nil {
		return nil, ecode.Wrap("AdviceUsage", "", err)
	}
	if v.Confirmed > 0 {
		cost := v.CostMicros / v.Confirmed
		v.CostPerConfirmedMicros = &cost
	}
	return v, nil
}
