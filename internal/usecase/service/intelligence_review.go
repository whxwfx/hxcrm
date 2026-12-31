package service

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *IntelReview) Decide(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.IntelDecisionInput) error {
	if in.Version < 1 || !required(in.Note, 1000) || !slices.Contains([]string{"publish", "reject", "withdraw"}, in.Action) ||
		len(in.Targets) > 500 || in.Action != "publish" && len(in.Targets) != 0 {
		return invalid()
	}
	targets := make(map[uuid.UUID]spec.IntelTargetInput, len(in.Targets))
	for _, t := range in.Targets {
		if _, ok := targets[t.OpportunityID]; ok || t.OpportunityID == uuid.Nil || t.AssignmentVersion < 1 || t.BusinessVersion < 1 || t.OpportunityVersion < 1 {
			return invalid()
		}
		targets[t.OpportunityID] = t
	}
	err := s.db.UpdateEdition(ctx, a, id, in, func(view *spec.IntelReviewView) (*spec.IntelDecisionView, error) {
		return intelDecision(a, in, targets, view)
	})
	return ecode.Wrap("IntelDecision", "", err)
}

// 持锁复核时只做本地计算，禁止把未经确认的候选写成影响事实。
func intelDecision(a spec.AccessScope, in spec.IntelDecisionInput, targets map[uuid.UUID]spec.IntelTargetInput, v *spec.IntelReviewView) (*spec.IntelDecisionView, error) {
	ed := v.Edition
	if ed.Version != in.Version {
		return nil, stale()
	}
	out := &spec.IntelDecisionView{Decision: entity.IntelDecision{EditionID: ed.ID, Version: ed.Version + 1,
		Action: in.Action, Note: in.Note, ActorID: a.ActorID, RequestID: a.RequestID}}
	switch {
	case in.Action == "reject" && ed.State == "pending":
		out.State = "rejected"
	case in.Action == "withdraw" && ed.State == "published":
		out.State = "withdrawn"
	case in.Action == "publish" && ed.State == "pending":
		out.State = "published"
		if len(v.Impacts) != len(targets) {
			return nil, stale()
		}
		users := map[uuid.UUID]bool{}
		for _, item := range v.Impacts {
			t, ok := targets[item.OpportunityID]
			if !ok || t.OpportunityVersion != item.OpportunityVersion || t.BusinessVersion != item.BusinessVersion ||
				t.AssignmentVersion != item.AssignmentVersion {
				return nil, stale()
			}
			users[item.OwnerID] = true
		}
		out.Impacts = v.Impacts
		text := strings.ToLower(v.Article.Title + "\n" + v.Article.Body)
		for _, sub := range v.Subscriptions {
			if strings.Contains(text, strings.ToLower(sub.Industry)) && slices.ContainsFunc(sub.Keywords, func(w string) bool { return strings.Contains(text, w) }) {
				users[sub.UserID] = true
			}
		}
		for user := range users {
			out.Recipients = append(out.Recipients, user)
		}
	default:
		return nil, stale()
	}
	return out, nil
}
