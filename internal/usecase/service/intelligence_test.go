package service

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func TestIntelEffectiveAtBoundary(t *testing.T) {
	now := time.Now().UTC()
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	old := entity.IntelEdition{ID: uuid.New(), Kind: "formal", Revision: 1, State: "published", EffectiveAt: &past}
	next := entity.IntelEdition{ID: uuid.New(), Kind: "formal", Revision: 2, State: "published", EffectiveAt: &future}
	view := &spec.IntelEventView{Editions: []entity.IntelEdition{next, old}}
	if id := view.CurrentAt(now); id == nil || *id != old.ID {
		t.Fatal(id)
	}
	if id := view.CurrentAt(future); id == nil || *id != next.ID {
		t.Fatal(id)
	}
	view.Editions[0].State = "withdrawn"
	view.Decisions = []entity.IntelDecision{{EditionID: next.ID, Action: "withdraw", CreatedAt: now}}
	if id := view.CurrentAt(future); id == nil || *id != old.ID {
		t.Fatal("提前撤回的修订不应替代现行版")
	}
	view.Decisions[0].CreatedAt = future
	if view.CurrentAt(future) != nil {
		t.Fatal("撤销已生效文件不能恢复旧口径")
	}
}

func TestIntelKeywords(t *testing.T) {
	words, err := intelKeywords([]string{" 处方 ", "Health", "health"})
	if err != nil || !slices.Equal(words, []string{"health", "处方"}) {
		t.Fatal(words, err)
	}
	for _, v := range [][]string{nil, {" "}, {strings.Repeat("词", 61)}, make([]string, 21)} {
		if _, err := intelKeywords(v); err == nil {
			t.Fatal(v)
		}
	}
}

type intelReviewStub struct {
	view   spec.IntelReviewView
	result *spec.IntelDecisionView
}

func (m *intelReviewStub) Candidates(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.ListResult[entity.IntelImpact], error) {
	panic("unexpected candidate query")
}
func (m *intelReviewStub) List(context.Context, spec.AccessScope, uuid.UUID, spec.PageQuery) (*spec.ListResult[entity.IntelImpact], error) {
	panic("unexpected list")
}
func (m *intelReviewStub) UpdateEdition(_ context.Context, _ spec.AccessScope, _ uuid.UUID, _ spec.IntelDecisionInput, decide func(*spec.IntelReviewView) (*spec.IntelDecisionView, error)) error {
	out, err := decide(&m.view)
	if err == nil {
		m.result = out
	}
	return err
}

func TestIntelDecisionVersionAndRecipients(t *testing.T) {
	id, owner, opp := uuid.New(), uuid.New(), uuid.New()
	m := &intelReviewStub{view: spec.IntelReviewView{
		Edition:       entity.IntelEdition{ID: id, State: "pending", Version: 1},
		Article:       entity.IntelArticle{Title: "药店公告", Body: "开放试点"},
		Impacts:       []entity.IntelImpact{{OwnerID: owner, OpportunityID: opp, AssignmentVersion: 2, BusinessVersion: 1, OpportunityVersion: 1}},
		Subscriptions: []entity.IntelSubscription{{UserID: owner, Industry: "药店", Keywords: []string{"试点"}}, {UserID: uuid.New(), Industry: "药店", Keywords: []string{"未命中"}}},
	}}
	review := NewIntelReview(m)
	a := spec.AccessScope{ActorID: uuid.New(), RequestID: "test"}
	in := spec.IntelDecisionInput{Action: "publish", Version: 1, Note: "核对", Targets: []spec.IntelTargetInput{{OpportunityID: opp, AssignmentVersion: 1, BusinessVersion: 1, OpportunityVersion: 1}}}
	if err := review.Decide(t.Context(), a, id, in); ecode.CodeOf(err) != ecode.ErrCodeConflict || m.result != nil {
		t.Fatal(err)
	}
	in.Targets[0].AssignmentVersion = 2
	if err := review.Decide(t.Context(), a, id, in); err != nil {
		t.Fatal(err)
	}
	if m.result.Decision.ActorID != a.ActorID || m.result.Decision.Version != 2 || !slices.Equal(m.result.Recipients, []uuid.UUID{owner}) {
		t.Fatal(m.result)
	}
}
