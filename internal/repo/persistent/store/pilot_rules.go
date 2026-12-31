package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func ruleRows(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := db.Model(&entity.AutomationRule{}).Where("business_id IN (?)", businesses(db, *a.Directory).Select("id"))
	for _, scope := range salesScopes(a) {
		q = scoped(q, scope)
	}
	return q
}
func (s *RuleStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.AutomationRule, error) {
	var v entity.AutomationRule
	err := ruleRows(s.db.WithContext(ctx), a).Where("id=?", id).Take(&v).Error
	return &v, directoryError(err)
}

func ruleTarget(tx *gorm.DB, g spec.PilotScope, r *entity.AutomationRule) error {
	var b entity.Business
	if err := businesses(tx, *g.Access.Directory).Where("id=? AND org_id=? AND status='active'", r.BusinessID, r.OrgID).Take(&b).Error; err != nil {
		return err
	}
	for _, a := range salesScopes(g.Access) {
		if !a.All && !a.Self && !slices.Contains(a.OrgIDs, r.OrgID) {
			return gorm.ErrRecordNotFound
		}
	}
	if err := checkLine(tx, r.OrgID, r.LineID); err != nil {
		return err
	}
	if r.Action == "message" {
		for _, scope := range []*spec.AccessScope{g.Comm, g.Review, g.Dispatch} {
			if scope == nil {
				continue
			}
			owner := g.Access.ActorID
			if scope == g.Review {
				owner = r.OwnerID
			}
			if _, err := contactFor(tx, *scope, &entity.Communication{OwnerID: owner, BusinessID: r.BusinessID, Channel: r.Channel, Purpose: r.Purpose, ContactID: *r.ContactID}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *RuleStore) Insert(ctx context.Context, g spec.PilotScope, r *entity.AutomationRule) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ruleTarget(tx, g, r); err != nil {
			return err
		}
		if _, err := ruleFact(tx, g, r); err != nil {
			return err
		}
		if err := tx.Create(r).Error; err != nil {
			return err
		}
		return pilotLog(tx, g.Access, "rule", r.ID, 1, "define", r.State, "")
	}))
}

func (s *RuleStore) UpdateVersion(ctx context.Context, g spec.PilotScope, r *entity.AutomationRule, action, note string) (*spec.RuleFactView, error) {
	var fact *spec.RuleFactView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur entity.AutomationRule
		if err := ruleRows(tx, g.Access).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", r.ID).Take(&cur).Error; err != nil {
			return err
		}
		if cur.Version != r.Version-1 {
			return conflict()
		}
		if action == "pause" || action == "disable" {
			if err := cancelPending(tx, g.Access, "rule_id=?", r.ID, action); err != nil {
				return err
			}
		} else {
			if err := ruleTarget(tx, g, r); err != nil {
				return err
			}
			var err error
			fact, err = ruleFact(tx, g, r)
			if err != nil {
				return err
			}
			if action == "simulate" {
				note += fmt.Sprintf(" [%s event=%s revision=%d]", fact.Reason, fact.EventID, fact.Revision)
			}
		}
		if err := changed(tx.Model(r).Where("version=?", cur.Version).Select("state", "publisher_id", "executor_id", "version", "updated_at").Updates(r)); err != nil {
			return err
		}
		return pilotLog(tx, g.Access, "rule", r.ID, r.Version, action, r.State, note)
	})
	return fact, directoryError(err)
}

// 只消费业务表已提交的版本，不接受客户端构造的命中结果和递归动作。
func ruleFact(tx *gorm.DB, g spec.PilotScope, r *entity.AutomationRule) (*spec.RuleFactView, error) {
	var f spec.RuleFactView
	if r.Trigger == "policy" {
		var v spec.IntelEventView
		a := *g.Intel
		if err := intelRows[entity.IntelEvent](tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND org_id=?", r.SourceID, r.OrgID).Take(&v.Event).Error; err != nil {
			return nil, err
		}
		var opp entity.Opportunity
		if err := assignedSales[entity.Opportunity](tx, *a.Sales).Where("id=? AND business_id=? AND line_id=?", r.OpportunityID, r.BusinessID, r.LineID).Take(&opp).Error; err != nil {
			return nil, err
		}
		if err := tx.Where("event_id=?", r.SourceID).Find(&v.Editions).Error; err != nil {
			return nil, err
		}
		if err := tx.Where("edition_id IN (?) AND action='withdraw'", tx.Model(&entity.IntelEdition{}).Select("id").Where("event_id=?", r.SourceID)).Find(&v.Decisions).Error; err != nil {
			return nil, err
		}
		if id := v.CurrentAt(time.Now()); id != nil {
			_, err := policyFacts(tx, a, spec.AssistantInput{SubjectID: *id, BusinessID: r.BusinessID, LineID: r.LineID, OpportunityID: r.OpportunityID})
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
			if err == nil {
				var d entity.IntelDecision
				if err := tx.Where("edition_id=? AND action='publish'", *id).Take(&d).Error; err != nil {
					return nil, err
				}
				for _, ed := range v.Editions {
					if ed.ID == *id {
						f.EventID = *id
						f.Revision = ed.Revision
						f.OccurredAt = d.CreatedAt
						f.Complete = true
					}
				}
			}
		}
	} else {
		src, err := lockSource(tx, *g.Metrics, r.SourceID)
		if err != nil {
			return nil, err
		}
		if src.OrgID != r.OrgID || src.LineID != r.LineID {
			return nil, gorm.ErrRecordNotFound
		}
		var binding entity.MetricBinding
		if err := tx.Where("source_id=? AND business_id=?", r.SourceID, r.BusinessID).Take(&binding).Error; err != nil {
			return nil, err
		}
		var events []entity.MetricEvent
		if err := tx.Where("binding_id=? AND state='accepted'", binding.ID).Select("DISTINCT ON (period) *").Order("period DESC, revision DESC").Limit(2).Find(&events).Error; err != nil {
			return nil, err
		}
		if len(events) > 0 {
			e := events[0]
			f.EventID = e.ID
			f.Period = e.Period
			f.Value = e.Value
			f.OccurredAt = e.OccurredAt
			f.Revision = e.Revision
			month, err := time.Parse("2006-01", e.Period)
			if err != nil {
				return nil, err
			}
			if len(events) == 2 && events[1].Period == month.AddDate(0, -1, 0).Format("2006-01") {
				f.BaseID = &events[1].ID
				f.Previous = events[1].Value
				f.Complete = e.Complete && events[1].Complete
			}
		}
	}
	f.Evaluate(*r, time.Now())
	return &f, nil
}
