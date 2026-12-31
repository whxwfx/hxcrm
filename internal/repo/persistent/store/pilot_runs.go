package store

import (
	"context"
	"reflect"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *RuleStore) Runs(ctx context.Context, a spec.AccessScope, id uuid.UUID) ([]entity.RuleRun, error) {
	db := s.db.WithContext(ctx)
	var rows []entity.RuleRun
	err := db.Where("rule_id=? AND rule_id IN (?)", id, ruleRows(db, a).Select("id")).Order("created_at DESC,id").Limit(100).Find(&rows).Error
	return rows, directoryError(err)
}
func (s *RuleStore) GetRun(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.RuleRun, error) {
	db := s.db.WithContext(ctx)
	var run entity.RuleRun
	err := db.Where("id=? AND rule_id IN (?)", id, ruleRows(db, a).Select("id")).Take(&run).Error
	return &run, directoryError(err)
}
func activeRule(tx *gorm.DB, a spec.AccessScope, id uuid.UUID) (*entity.AutomationRule, error) {
	var r entity.AutomationRule
	if err := ruleRows(tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).Take(&r).Error; err != nil {
		return nil, err
	}
	if r.State != "active" || r.ExecutorID == nil || *r.ExecutorID != a.ActorID {
		return nil, conflict()
	}
	return &r, nil
}
func checkRuleDelivery(tx *gorm.DB, g spec.PilotScope, v *entity.Communication) error {
	r, err := activeRule(tx, *g.Rule, *v.RuleID)
	if err != nil {
		return err
	}
	f, err := ruleFact(tx, g, r)
	if err != nil {
		return err
	}
	if !f.Matched {
		return errObsoleteRule
	}
	var run entity.RuleRun
	if err := tx.Where("rule_id=? AND communication_id=? AND state='queued'", r.ID, v.ID).Take(&run).Error; err != nil {
		return err
	}
	if run.EventID != f.EventID || !reflect.DeepEqual(run.BaseID, f.BaseID) {
		return errObsoleteRule
	}
	return nil
}
func (s *RuleStore) InsertRun(ctx context.Context, g spec.PilotScope, expected *entity.AutomationRule, v *entity.RuleRun) (*entity.RuleRun, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := activeRule(tx, g.Access, expected.ID)
		if err != nil {
			return err
		}
		if r.Version != expected.Version {
			return conflict()
		}
		if err := ruleTarget(tx, g, r); err != nil {
			return err
		}
		f, err := ruleFact(tx, g, r)
		if err != nil {
			return err
		}
		if !f.Matched {
			return conflict()
		}
		var old entity.RuleRun
		result := tx.Where("rule_id=? AND event_id=? AND action=?", r.ID, f.EventID, r.Action).Limit(1).Find(&old)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 0 {
			*v = old
			return nil
		}
		v.EventID, v.BaseID, v.Period, v.Revision = f.EventID, f.BaseID, f.Period, f.Revision
		now := time.Now().UTC()
		if r.Action == "task" {
			due := now.AddDate(0, 0, 1)
			task := &entity.SalesTask{ID: uuid.New(), BusinessID: r.BusinessID, Kind: "todo", Title: r.Title, DueAt: due, RemindAt: due, State: "open", Version: 1}
			if err := NewSalesTaskStore(tx).Insert(ctx, *g.Follow, task); err != nil {
				return err
			}
			v.TaskID = &task.ID
			v.State = "created"
		} else {
			msg := &entity.Communication{ID: uuid.New(), OwnerID: v.ActorID, BusinessID: r.BusinessID, ContactID: *r.ContactID, Channel: r.Channel, Purpose: r.Purpose, Account: r.Account, RuleID: &r.ID, ExternalID: "rule-" + v.ID.String(), Body: r.Title, ReviewedBy: r.PublisherID, Direction: "outbound", State: "queued", Version: 1, RequestID: v.RequestID, DueAt: now}
			if err := insertCommunication(tx, *g.Comm, msg); err != nil {
				return err
			}
			v.CommunicationID = &msg.ID
			v.State = "queued"
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		return pilotLog(tx, g.Access, "run", v.ID, 1, "execute", v.State, "")
	})
	return v, directoryError(err)
}
func (s *RuleStore) UpdateRun(ctx context.Context, g spec.PilotScope, v *entity.RuleRun, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if v.TaskID != nil {
			var task entity.SalesTask
			if err := tasksFor(tx, *g.Follow, true).Where("id=?", v.TaskID).Take(&task).Error; err != nil {
				return err
			}
			if task.State == "open" {
				task.Version++
				task.State = "cancelled"
				if err := NewSalesTaskStore(tx).UpdateVersion(ctx, *g.Follow, task, "cancel", note); err != nil {
					return err
				}
			} else if task.State != "cancelled" {
				v.State = "correction"
			}
		} else {
			var msg entity.Communication
			if err := commRows(tx, *g.Comm).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", v.CommunicationID).Take(&msg).Error; err != nil {
				return err
			}
			switch msg.State {
			case "unknown":
				return conflict()
			case "sent":
				v.State = "correction"
			case "queued", "failed":
				msg.Version++
				msg.State = "cancelled"
				msg.Result = "compensated"
				if err := updateComm(tx, g.Access, &msg, "compensate", note); err != nil {
					return err
				}
			}
		}
		if err := changed(tx.Model(v).Where("version=?", v.Version-1).Select("state", "version").Updates(v)); err != nil {
			return err
		}
		return pilotLog(tx, g.Access, "run", v.ID, v.Version, "compensate", v.State, note)
	}))
}
