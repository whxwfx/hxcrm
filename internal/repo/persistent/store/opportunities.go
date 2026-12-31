package store

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *OpportunityStore) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.ListResult[entity.Opportunity], error) {
	db := s.db.WithContext(ctx)
	query := byOwner(db, salesFilter(assignedSales[entity.Opportunity](db, a), q), q.OwnerID)
	if q.LineID != nil {
		query = query.Where("line_id=?", *q.LineID)
	}
	if q.Stage != "" {
		query = query.Where("stage=?", q.Stage)
	}
	if q.From != nil {
		query = query.Where("review_at>=?", q.From)
	}
	if q.Until != nil {
		query = query.Where("review_at<?", q.Until)
	}
	return page[entity.Opportunity](query, q.PageQuery, "created_at DESC,id")
}
func (s *OpportunityStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.OpportunityView, error) {
	db := s.db.WithContext(ctx)
	var v spec.OpportunityView
	if err := assignedSales[entity.Opportunity](db, a).Where("id=?", id).Take(&v.Opportunity).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := members(db, v.Opportunity.ResponsibilityID, &v.Members); err != nil {
		return nil, err
	}
	return &v, history(db, "opportunity", id, v.Opportunity.Version, &v.History)
}

func (s *OpportunityStore) Insert(ctx context.Context, a spec.AccessScope, o *entity.Opportunity, lead *entity.SalesLead) (uuid.UUID, error) {
	id := o.ID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := salesBusiness(tx, a, o.BusinessID)
		if err != nil {
			return err
		}
		if err := checkLine(tx, org, o.LineID); err != nil {
			return err
		}
		action := "create"
		if lead != nil {
			// 先锁主体再锁线索。并发提交和断线重试返回同一个已授权的目标。
			var current entity.SalesLead
			if err := leads(tx, a).Where("id=?", lead.ID).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&current).Error; err != nil {
				return err
			}
			if current.OwnerID == nil || *current.OwnerID != a.ActorID {
				return conflict()
			}
			if current.State == "converted" {
				var existing entity.Opportunity
				if err := assignedSales[entity.Opportunity](tx, a).Where("lead_id=?", lead.ID).Take(&existing).Error; err != nil {
					return err
				}
				id = existing.ID
				return nil
			}
			if current.Version != lead.Version || current.State != "assessing" {
				return conflict()
			}
			current.State = "converted"
			current.Version++
			if err := saveLead(tx, a, current, "convert", ""); err != nil {
				return err
			}
			action = "convert"
		} else {
			var count int64
			if err := tx.Model(&entity.SalesLead{}).Where("business_id=? AND line_id=? AND state NOT IN ('converted','invalid')", o.BusinessID, o.LineID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return conflict()
			}
		}
		if o.PreviousID != nil {
			var prior entity.Opportunity
			if err := assignedSales[entity.Opportunity](tx, a).Where("id=? AND state='lost'", *o.PreviousID).Take(&prior).Error; err != nil {
				return err
			}
			if err := lockAssignment(tx, a, prior.Assignment); err != nil {
				return err
			}
			if err := checkParticipant(tx, a, prior.Assignment); err != nil {
				return err
			}
			action = "restart"
		}
		o.ResponsibilityID, err = registerSales(tx, a, "opportunity", id, org, a.ActorID)
		if err != nil {
			return err
		}
		if err := tx.Omit("Assignment").Create(o).Error; err != nil {
			return err
		}
		return salesChange(tx, a, "opportunity", id, 1, action, o.State, o.Stage, o.NextStep, o)
	})
	return id, directoryError(err)
}

// 加锁后复核协作资格，防止并发撤权后继续写入。
func checkParticipant(tx *gorm.DB, a spec.AccessScope, r entity.Responsibility) error {
	if r.OwnerID != nil && *r.OwnerID == a.ActorID {
		return nil
	}
	var member entity.SalesMember
	return tx.Where("responsibility_id=? AND user_id=?", r.ID, a.ActorID).Take(&member).Error
}

func (s *OpportunityStore) UpdateVersion(ctx context.Context, a spec.AccessScope, o entity.Opportunity, action, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAssignment(tx, a, o.Assignment); err != nil {
			return err
		}
		if action != "win" {
			if err := checkParticipant(tx, a, o.Assignment); err != nil {
				return err
			}
		}
		r := tx.Model(&entity.Opportunity{}).Where("id=? AND version=?", o.ID, o.Version-1).Select("needs", "decision_chain", "stage", "state", "next_step", "amount_cents", "probability", "expected_at", "review_at", "reason", "evidence", "version").Updates(&o)
		if err := changed(r); err != nil {
			return err
		}
		return salesChange(tx, a, "opportunity", o.ID, o.Version, action, o.State, o.Stage, note, o)
	}))
}
