package store

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type AdviceStore struct{ db *gorm.DB }

func NewAdviceStore(db *gorm.DB) *AdviceStore { return &AdviceStore{db} }

func personalAdvice(tx *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := tx.Model(&entity.Advice{}).Where("actor_id=?", a.ActorID)
	for _, g := range salesScopes(a) {
		if !g.Self && !g.All {
			q = q.Where("org_id IN ?", g.OrgIDs)
		}
	}
	return q
}

func (s *AdviceStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.Advice, error) {
	var v entity.Advice
	err := personalAdvice(s.db.WithContext(ctx), a).Where("id=?", id).Take(&v).Error
	return &v, directoryError(err)
}

func checkAdviceFacts(tx *gorm.DB, g spec.AssistantScope, v *entity.Advice) error {
	q := spec.AssistantInput{Tool: v.Tool, BusinessID: v.BusinessID, LineID: v.LineID, SubjectID: v.SubjectID, OpportunityID: v.OpportunityID}
	fresh, err := assistantFacts(tx, g, q, v.Path)
	if err != nil {
		return err
	}
	if fresh.OrgID != v.OrgID || !slices.Equal(fresh.Facts, v.Facts) {
		return conflict()
	}
	return nil
}

func (s *AdviceStore) Insert(ctx context.Context, g spec.AssistantScope, v *entity.Advice) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := checkAdviceFacts(tx, g, v); err != nil {
			return err
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		return salesChange(tx, g.Access, "advice", v.ID, 1, "generate", v.State, v.Tool, v.Failure, v)
	}))
}

func (s *AdviceStore) UpdateVersion(ctx context.Context, g spec.AssistantScope, v *entity.Advice, task *entity.SalesTask) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current entity.Advice
		if err := personalAdvice(tx, g.Access).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", v.ID).Take(&current).Error; err != nil {
			return err
		}
		if current.Version != v.Version-1 {
			return conflict()
		}
		if v.State != "invalidated" || len(v.Facts) > 0 {
			if err := checkAdviceFacts(tx, g, v); err != nil {
				return err
			}
		}
		if task != nil {
			if g.Follow == nil || current.State != "pending" || v.State != "confirmed" || task.BusinessID != current.BusinessID {
				return conflict()
			}
			if task.Kind == "visit" {
				// 不同主体的建议也可能占用同一个人的时段。
				if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?,0))", "assistant-visit:"+g.Access.ActorID.String()).Error; err != nil {
					return err
				}
				var n int64
				if err := tasksFor(tx, *g.Follow, true).Where("due_at=? AND state IN ('open','doing')", task.DueAt).Count(&n).Error; err != nil {
					return err
				}
				if n != 0 {
					return conflict()
				}
			}
			// M08 负责登记主责、行动与历史，嵌套事务服从本次确认的最终提交。
			if err := NewSalesTaskStore(tx).Insert(ctx, *g.Follow, task); err != nil {
				return err
			}
			v.TaskID = &task.ID
		}
		fields := []string{"version", "state", "decided_by", "decided_at", "note", "task_id"}
		if v.State == "pending" {
			fields = append(fields, "title", "kind", "manual", "refs")
		}
		update := tx.Model(&entity.Advice{}).Where("id=? AND version=?", v.ID, current.Version).
			Select(fields).Updates(v)
		if err := changed(update); err != nil {
			return err
		}
		return salesChange(tx, g.Access, "advice", v.ID, v.Version, v.State, v.State, v.Tool, v.Note, v)
	}))
}

func (s *AdviceStore) Usage(ctx context.Context, a spec.AccessScope, line uuid.UUID) (*spec.AdviceUsageView, error) {
	var out spec.AdviceUsageView
	err := personalAdvice(s.db.WithContext(ctx), a).Where("line_id=?", line).
		Select(`count(*) AS requests,coalesce(sum(steps),0) AS model_calls,coalesce(sum(tokens),0) AS tokens,
 coalesce(sum(cost_micros),0) AS cost_micros,
 count(*) FILTER (WHERE state='confirmed' AND NOT manual) AS confirmed`).Scan(&out).Error
	return &out, directoryError(err)
}
