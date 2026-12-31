package store

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// releaseWork 与主责释放共用事务。只清理可再次执行的工作，已发出但结果未知的通信仍须对账。
func releaseWork(tx *gorm.DB, a spec.AccessScope, owner uuid.UUID) error {
	var rules []entity.AutomationRule
	if err := orgRows(tx.Model(&rules), &a).Clauses(clause.Returning{}).
		Where("executor_id=? AND state='active'", owner).
		Updates(map[string]any{"state": "paused", "executor_id": nil, "version": gorm.Expr("version+1")}).Error; err != nil {
		return err
	}
	for _, r := range rules {
		if err := pilotLog(tx, a, "rule", r.ID, r.Version, "pause", r.State, "inactive"); err != nil {
			return err
		}
		if err := cancelPending(tx, a, "rule_id=?", r.ID, "inactive"); err != nil {
			return err
		}
	}
	if err := cancelCommunications(tx, a, orgRows(tx.Where("owner_id=?", owner), &a), "inactive"); err != nil {
		return err
	}
	var leads []entity.SalesLead
	if err := orgRows(tx.Model(&leads), &a).Clauses(clause.Returning{}).
		Where("owner_id=? AND state IN ('claimed','assessing','deferred')", owner).
		Updates(map[string]any{"owner_id": nil, "state": "open", "assessment": "", "resume_when": "", "round": gorm.Expr("round+1"), "version": gorm.Expr("version+1")}).Error; err != nil {
		return err
	}
	for _, l := range leads {
		if err := salesChange(tx, a, "lead", l.ID, l.Version, "recycle", l.State, "", "inactive", l); err != nil {
			return err
		}
	}
	return orgRows(tx.Model(&entity.ImportBatch{}), &a).Where("owner_id=? AND state='processing'", owner).
		Updates(map[string]any{"state": "paused", "message": "inactive", "request_id": a.RequestID, "run_id": uuid.New()}).Error
}
