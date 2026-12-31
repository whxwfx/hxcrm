package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ImportQueueStore) NextChunk(ctx context.Context, limit int) (*spec.ImportChunk, error) {
	db := s.db.WithContext(ctx)
	var v spec.ImportChunk
	err := db.Where("state='processing'").Order("updated_at,id").Take(&v.Batch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, directoryError(err)
	}
	if err = db.Where("id=?", v.Batch.SourceID).Take(&v.Source).Error; err != nil {
		return nil, directoryError(err)
	}
	err = db.Where("batch_id=? AND row_no>?", v.Batch.ID, v.Batch.Processed).Order("row_no").Limit(limit).Find(&v.Rows).Error
	return &v, directoryError(err)
}

func (s *ImportQueueStore) Pause(ctx context.Context, b entity.ImportBatch, reason string) error {
	return directoryError(s.db.WithContext(ctx).Model(&entity.ImportBatch{}).
		Where("id=? AND state='processing' AND run_id=? AND processed=?", b.ID, b.RunID, b.Processed).
		Updates(map[string]any{"state": "paused", "message": reason}).Error)
}

func (s *ImportQueueStore) ClearExpired(ctx context.Context) error {
	db := s.db.WithContext(ctx)
	now := time.Now()
	if err := db.Model(&entity.Contact{}).Where("expires_at<=? AND value<>''", now).UpdateColumn("value", "").Error; err != nil {
		return directoryError(err)
	}
	ids := db.Model(&entity.ImportBatch{}).Select("id").Where("source_id IN (?)", db.Model(&entity.ImportSource{}).Select("id").Where("expires_at<=?", now))
	return directoryError(db.Model(&entity.ImportRow{}).Where("batch_id IN (?) AND raw <> '{}'::jsonb", ids).UpdateColumn("raw", entity.JSONB("{}")).Error)
}

func (s *ImportQueueStore) UpdateChunk(ctx context.Context, b entity.ImportBatch, c spec.ImportChanges) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 同一批次允许多个实例抢到同一段，只有游标和运行标识都匹配才提交。
		n := b.Processed + len(c.Rows)
		state := "processing"
		if n == b.Total {
			state = "completed"
		}
		q := tx.Model(&entity.ImportBatch{}).Where("id=? AND run_id=? AND processed=? AND state='processing'", b.ID, b.RunID, b.Processed)
		if err := changed(q.Updates(map[string]any{"processed": n, "state": state})); err != nil {
			return err
		}
		return writeRows(tx, b, c)
	}))
}

func (s *ImportReviewWriterStore) UpdateReviewedRow(ctx context.Context, a spec.AccessScope, b entity.ImportBatch, c spec.ImportChanges) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current entity.ImportBatch
		if err := visible[entity.ImportBatch](tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND state='completed' AND owner_id<>?", b.ID, a.ActorID).Take(&current).Error; err != nil {
			return err
		}
		v := c.Rows[0]
		var row entity.ImportRow
		if err := tx.Where("batch_id=? AND row_no=?", b.ID, v.RowNo).Take(&row).Error; err != nil {
			return err
		}
		if row.Result != "review" || row.ReviewedBy != nil {
			return conflict()
		}
		if v.Decision == "link" && v.BusinessID != nil && v.ExpectedVersion > 0 {
			var linked entity.Business
			if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND org_id=? AND version=? AND status='active'", v.BusinessID, b.OrgID, v.ExpectedVersion).Take(&linked).Error; err != nil {
				return err
			}
		}
		// 同一批不允许对同一主体执行多次写入，以便按行回退。
		if v.WrittenVersion > 0 && v.BusinessID != nil {
			var count int64
			if err := tx.Model(&entity.ImportRow{}).Where("batch_id=? AND business_id=? AND written_version>0", b.ID, v.BusinessID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return conflict()
			}
		}
		return writeRows(tx, b, c)
	}))
}

// 更新前按固定顺序锁定并复查版本，避免预览后的人工作业被覆盖。
func saveVersions(tx *gorm.DB, org uuid.UUID, items []entity.Business) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(items))
	expected := make(map[uuid.UUID]int64, len(items))
	for _, b := range items {
		ids = append(ids, b.ID)
		expected[b.ID] = b.Version - 1
	}
	var locked []entity.Business
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("org_id=? AND id IN ?", org, ids).Order("id").Find(&locked).Error; err != nil {
		return err
	}
	if len(locked) != len(items) {
		return conflict()
	}
	for _, b := range locked {
		if expected[b.ID] != b.Version {
			return conflict()
		}
	}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoUpdates: clause.AssignmentColumns([]string{"name", "address", "phone", "status", "version", "updated_at"})}).CreateInBatches(items, 500).Error
}

func writeRows(tx *gorm.DB, b entity.ImportBatch, c spec.ImportChanges) error {
	var n int64
	if err := tx.Model(&entity.ImportSource{}).Where("id=? AND expires_at>?", b.SourceID, time.Now()).Count(&n).Error; err != nil {
		return err
	}
	if n != 1 {
		return conflict()
	}
	if len(c.Created) > 0 {
		if err := tx.CreateInBatches(c.Created, 500).Error; err != nil {
			return err
		}
	}
	if err := saveVersions(tx, b.OrgID, c.Updated); err != nil {
		return err
	}
	if len(c.Revisions) > 0 {
		if err := tx.CreateInBatches(c.Revisions, 500).Error; err != nil {
			return err
		}
	}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "batch_id"}, {Name: "row_no"}},
		DoUpdates: clause.AssignmentColumns([]string{"business_id", "result", "reason", "expected_version", "written_version", "decision", "reviewed_by", "review_note", "reviewed_at"})}).CreateInBatches(c.Rows, 500).Error
}
