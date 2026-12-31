package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type IntelSourceInput struct {
	OrgID     uuid.UUID
	Name      string
	Host      string
	Kind      string
	License   string
	ExpiresAt *time.Time
}

type IntelSubscriptionInput struct {
	OrgID    uuid.UUID
	LineID   uuid.UUID
	SourceID *uuid.UUID
	Region   string
	Industry string
	Keywords []string
}

type IntelArticleInput struct {
	SourceID    uuid.UUID
	ExternalID  string
	Issuer      string
	DocumentNo  string
	Link        string
	Title       string
	Body        string
	Kind        string
	Original    *bool
	Revision    int64
	LineID      uuid.UUID
	Region      string
	Keywords    []string
	PublishedAt time.Time
	EffectiveAt *time.Time
}

type IntelTargetInput struct {
	OpportunityID      uuid.UUID
	OpportunityVersion int64
	AssignmentVersion  int64
	BusinessVersion    int64
}

type IntelDecisionInput struct {
	Version int64
	Action  string
	Note    string
	Targets []IntelTargetInput
}

type IntelQuery struct {
	PageQuery
	LineID         *uuid.UUID
	Region, Search string
}

type IntelEventView struct {
	Event     entity.IntelEvent
	Editions  []entity.IntelEdition
	CurrentID *uuid.UUID
	Decisions []entity.IntelDecision
}

type IntelReceiptView struct {
	EventID, ArticleID uuid.UUID
	EditionID          *uuid.UUID
}

type IntelReviewView struct {
	Edition       entity.IntelEdition
	Article       entity.IntelArticle
	Subscriptions []entity.IntelSubscription
	Impacts       []entity.IntelImpact
}

type IntelDecisionView struct {
	Decision   entity.IntelDecision
	State      string
	Impacts    []entity.IntelImpact
	Recipients []uuid.UUID
}

// 已生效版本撤回后不自动恢复旧口径。未来版本、待审稿和征求意见稿不参与计算。
func (v *IntelEventView) CurrentAt(now time.Time) *uuid.UUID {
	withdrawn := map[uuid.UUID]time.Time{}
	for _, decision := range v.Decisions {
		if decision.Action == "withdraw" {
			withdrawn[decision.EditionID] = decision.CreatedAt
		}
	}
	var latest entity.IntelEdition
	for _, e := range v.Editions {
		// 在生效前已撤回的文件从未取代旧版。
		if at, ok := withdrawn[e.ID]; ok && e.EffectiveAt != nil && at.Before(*e.EffectiveAt) {
			continue
		}
		if e.Kind == "formal" && e.EffectiveAt != nil && !e.EffectiveAt.After(now) &&
			(e.State == "published" || e.State == "withdrawn") && e.Revision > latest.Revision {
			latest = e
		}
	}
	if latest.State != "published" {
		return nil
	}
	return &latest.ID
}
