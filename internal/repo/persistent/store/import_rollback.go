package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ImportRollbackStore) CountReferences(ctx context.Context, a spec.AccessScope, id uuid.UUID) (spec.RollbackView, error) {
	return s.versions(ctx, a, id, false)
}

func (s *ImportRollbackStore) RestoreVersions(ctx context.Context, a spec.AccessScope, id uuid.UUID) (spec.RollbackView, error) {
	return s.versions(ctx, a, id, true)
}

// 回退按行保存原目标和写入版本。所有分段共用一个事务，影响预览不代替提交时重查。
func (s *ImportRollbackStore) versions(ctx context.Context, a spec.AccessScope, id uuid.UUID, write bool) (spec.RollbackView, error) {
	var out spec.RollbackView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var b entity.ImportBatch
		q := visible[entity.ImportBatch](tx, a)
		if write {
			q = q.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		if err := q.Where("id=?", id).Take(&b).Error; err != nil {
			return err
		}
		if b.State != "completed" && b.State != "paused" {
			return conflict()
		}
		var last int
		for {
			var rows []entity.ImportRow
			if err := tx.Where("batch_id=? AND written_version>0 AND row_no>?", id, last).Order("row_no").Limit(500).Find(&rows).Error; err != nil {
				return err
			}
			if len(rows) == 0 {
				break
			}
			last = rows[len(rows)-1].RowNo
			out.Affected += int64(len(rows))
			blocked, err := restorePage(tx, a, b, rows, write, &out)
			if err != nil {
				return err
			}
			out.Blocked += blocked
		}
		if !write {
			return nil
		}
		return tx.Model(&b).Updates(map[string]any{"state": "rolled_back", "rolled_back_by": a.ActorID, "request_id": a.RequestID}).Error
	})
	return out, directoryError(err)
}

func restorePage(tx *gorm.DB, a spec.AccessScope, b entity.ImportBatch, rows []entity.ImportRow, write bool, out *spec.RollbackView) (int64, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, *row.BusinessID)
	}
	var current []entity.Business
	query := tx.Where("org_id=? AND id IN ?", b.OrgID, ids).Order("id")
	if write {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := query.Find(&current).Error; err != nil {
		return 0, err
	}
	byID := map[uuid.UUID]entity.Business{}
	for _, v := range current {
		byID[v.ID] = v
	}
	linked := map[uuid.UUID]bool{}
	for _, link := range []struct {
		model any
		count *int64
	}{{&entity.Operation{}, &out.Operations}, {&entity.Affiliation{}, &out.Affiliations}, {&entity.Qualification{}, &out.Qualifications}} {
		var found []uuid.UUID
		if err := tx.Model(link.model).Distinct("business_id").Where("business_id IN ?", ids).Pluck("business_id", &found).Error; err != nil {
			return 0, err
		}
		*link.count += int64(len(found))
		for _, id := range found {
			linked[id] = true
		}
	}
	// 销售与跟进记录引用原主体。回退只披露受保护的行，不泄露销售详情。
	for _, model := range []any{&entity.SalesLead{}, &entity.Opportunity{}, &entity.Customer{}, &entity.Activity{}, &entity.SalesTask{}, &entity.Quote{}, &entity.ContractParty{}, &entity.Cooperation{}, &entity.MetricBinding{}, &entity.MarketRow{}, &entity.IntelImpact{}, &entity.Advice{}, &entity.Communication{}, &entity.AutomationRule{}} {
		var found []uuid.UUID
		if err := tx.Model(model).Distinct("business_id").Where("business_id IN ?", ids).Pluck("business_id", &found).Error; err != nil {
			return 0, err
		}
		for _, id := range found {
			linked[id] = true
		}
	}
	// 任一方向的历史关系都保护原主体，导入权限不授予关系明细或分项统计。
	for _, end := range []string{"from", "to"} {
		var found []uuid.UUID
		col := end + "_id"
		if err := tx.Model(&entity.Relation{}).Distinct(col).Where(end+"_type='business' AND "+col+" IN ?", ids).Pluck(col, &found).Error; err != nil {
			return 0, err
		}
		for _, id := range found {
			linked[id] = true
		}
	}
	// 只读取逐行写入的前一版本。不能根据当前名称或代码反推回退对象。
	var revisions []entity.BusinessRevision
	if write {
		if err := tx.Model(&entity.BusinessRevision{}).Joins("JOIN crm_import_rows r ON r.business_id=crm_business_revisions.business_id AND r.written_version=crm_business_revisions.version+1").
			Where("r.batch_id=? AND r.row_no BETWEEN ? AND ?", b.ID, rows[0].RowNo, rows[len(rows)-1].RowNo).Find(&revisions).Error; err != nil {
			return 0, err
		}
	}
	previous := map[uuid.UUID]entity.BusinessRevision{}
	for _, rev := range revisions {
		previous[rev.BusinessID] = rev
	}
	var restored []entity.Business
	var history []entity.BusinessRevision
	var blocked, okRows []int
	for _, row := range rows {
		v, ok := byID[*row.BusinessID]
		if !ok || v.Version != row.WrittenVersion {
			out.LaterChanges++
		}
		if !ok || v.Version != row.WrittenVersion || linked[v.ID] {
			blocked = append(blocked, row.RowNo)
			continue
		}
		if !write {
			continue
		}
		if row.Result == "create" {
			v.Status = "rolled_back"
		} else {
			old, ok := previous[v.ID]
			if !ok || old.Version != v.Version-1 {
				return 0, conflict()
			}
			v.Name, v.Address, v.Phone, v.Status = old.Name, old.Address, old.Phone, old.Status
		}
		v.Version++
		v.UpdatedAt = time.Now()
		restored = append(restored, v)
		history = append(history, entity.BusinessRevision{BusinessID: v.ID, Version: v.Version, Name: v.Name, Address: v.Address, Phone: v.Phone, Status: v.Status,
			ActorID: a.ActorID, RequestID: a.RequestID, Evidence: "rollback", BatchID: &b.ID, RowNo: &row.RowNo})
		okRows = append(okRows, row.RowNo)
	}
	if write {
		if err := saveVersions(tx, b.OrgID, restored); err != nil {
			return 0, err
		}
		if len(history) > 0 {
			if err := tx.CreateInBatches(history, 500).Error; err != nil {
				return 0, err
			}
		}
		for state, nos := range map[string][]int{"review": blocked, "reverted": okRows} {
			if len(nos) > 0 {
				if err := tx.Model(&entity.ImportRow{}).Where("batch_id=? AND row_no IN ?", b.ID, nos).Update("rollback", state).Error; err != nil {
					return 0, err
				}
			}
		}
	}
	return int64(len(blocked)), nil
}
