package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func snapshots(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := orgRows(db.Model(&entity.MarketSnapshot{}), &a, a.Read, a.Directory, a.Sales, a.Commerce, a.Relations)
	if a.Metrics == nil {
		return q.Where("source_id IS NULL")
	}
	if !a.Metrics.All {
		q = q.Where("(source_id IS NULL OR org_id IN ?)", a.Metrics.OrgIDs)
	}
	return q
}

func (s *MarketStore) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.ListResult[entity.MarketSnapshot], error) {
	db := snapshots(s.db.WithContext(ctx), a)
	if q.LineID != nil {
		db = db.Where("line_id=?", q.LineID)
	}
	if q.Period != "" {
		db = db.Where("period=?", q.Period)
	}
	return page[entity.MarketSnapshot](db, q.PageQuery, "created_at DESC,id")
}

func (s *MarketStore) Rows(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.MarketSnapshot, []entity.MarketRow, error) {
	db := s.db.WithContext(ctx)
	var snap entity.MarketSnapshot
	if err := snapshots(db, a).Where("id=?", id).Take(&snap).Error; err != nil {
		return nil, nil, directoryError(err)
	}
	var rows []entity.MarketRow
	err := db.Where("snapshot_id=?", id).Order("business_id").Find(&rows).Error
	return &snap, rows, directoryError(err)
}

func (s *MarketStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.MarketSnapshot, rows []entity.MarketRow) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ids := make([]uuid.UUID, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.BusinessID)
		}
		var found []uuid.UUID
		if err := salesBusinesses(tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id IN ? AND org_id=?", ids, v.OrgID).Order("id").Pluck("id", &found).Error; err != nil {
			return err
		}
		if len(found) != len(ids) {
			return conflict()
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		return tx.CreateInBatches(&rows, 500).Error
	}))
}

func marketTargets(tx *gorm.DB, in spec.MarketInput, now time.Time) ([]entity.Business, error) {
	ids := map[uuid.UUID]bool{}
	for _, t := range in.Targets {
		ids[t.BusinessID] = true
	}
	if len(in.BrandIDs) > 0 {
		var n int64
		if err := tx.Model(&entity.Brand{}).Where("org_id=? AND id IN ?", in.OrgID, in.BrandIDs).Count(&n).Error; err != nil {
			return nil, err
		}
		if n != int64(len(in.BrandIDs)) {
			return nil, gorm.ErrRecordNotFound
		}
		var extra []uuid.UUID
		day := now.Format("2006-01-02")
		if err := tx.Model(&entity.Relation{}).Distinct("from_id").Where("org_id=? AND from_type='business' AND to_type='brand' AND to_id IN ? AND state='verified'", in.OrgID, in.BrandIDs).
			Where("kind IN ? AND start_date<=? AND (end_date IS NULL OR end_date>?)", []string{"holder", "operator", "license", "franchise"}, day, day).Limit(10001).Pluck("from_id", &extra).Error; err != nil {
			return nil, err
		}
		for _, id := range extra {
			ids[id] = true
		}
	}
	if len(ids) > 10000 {
		return nil, conflict()
	}
	var all []uuid.UUID
	for id := range ids {
		all = append(all, id)
	}
	var targets []entity.Business
	if err := tx.Select("id", "name").Where("org_id=? AND id IN ? AND status<>'rolled_back'", in.OrgID, all).Find(&targets).Error; err != nil {
		return nil, err
	}
	if len(targets) != len(all) {
		return nil, gorm.ErrRecordNotFound
	}
	return targets, nil
}

// 同一事务快照采集事实，期间用于同期事件，存量按观察时点。
func (s *MarketStore) LoadFacts(ctx context.Context, a spec.AccessScope, in spec.MarketInput, now time.Time) (*spec.MarketDataView, error) {
	var d spec.MarketDataView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := checkLine(tx, in.OrgID, in.LineID); err != nil {
			return err
		}
		var err error
		d.Targets, err = marketTargets(tx, in, now)
		if err != nil {
			return err
		}
		var ids []uuid.UUID
		for _, b := range d.Targets {
			ids = append(ids, b.ID)
		}
		line := func() *gorm.DB { return tx.Where("business_id IN ? AND line_id=?", ids, in.LineID) }
		// 每个快照属于单个组织。已交给其他部门的项目不能借主体归属进入本部门报表。
		assigned := func() *gorm.DB {
			return line().Where("responsibility_id IN (?)", tx.Model(&entity.Responsibility{}).Select("id").Where("org_id=?", in.OrgID))
		}
		start, _ := time.Parse("2006-01", in.Period)
		until := start.AddDate(0, 1, 0)
		leads := line().Where("created_at>=? AND created_at<?", start, until)
		if in.BatchID != nil {
			var batch entity.ImportBatch
			if err := tx.Where("org_id=? AND id=?", in.OrgID, in.BatchID).Take(&batch).Error; err != nil {
				return err
			}
			leads = leads.Where("batch_id=?", in.BatchID)
		}
		if err := leads.Select("business_id", "state").Find(&d.Leads).Error; err != nil {
			return err
		}
		if err := assigned().Select("id", "business_id", "state").Find(&d.Opportunities).Error; err != nil {
			return err
		}
		if err := tx.Select("resource_id", "action").Where("resource_type='opportunity' AND resource_id IN (?) AND action IN ('win','lose') AND created_at>=? AND created_at<?", assigned().Model(&entity.Opportunity{}).Select("id"), start, until).Find(&d.Outcomes).Error; err != nil {
			return err
		}
		signed := func() *gorm.DB { return assigned().Model(&entity.Contract{}).Where("signed_at IS NOT NULL") }
		if err := signed().Select("id", "business_id").Find(&d.Contracts).Error; err != nil {
			return err
		}
		if err := tx.Where("contract_id IN (?)", signed().Select("id")).Find(&d.SignedSites).Error; err != nil {
			return err
		}
		if err := assigned().Select("id", "business_id", "state").Find(&d.Cooperations).Error; err != nil {
			return err
		}
		if err := tx.Where("cooperation_id IN (?) AND live_at IS NOT NULL", assigned().Model(&entity.Cooperation{}).Select("id")).
			Where("operation_id IN (?)", tx.Model(&entity.Operation{}).Select("id").Where("end_date IS NULL OR end_date>?", now.Format("2006-01-02"))).Find(&d.Rollouts).Error; err != nil {
			return err
		}
		if in.SourceID != nil {
			var source entity.MetricSource
			if err := tx.Where("id=? AND org_id=? AND line_id=? AND expires_at>?", in.SourceID, in.OrgID, in.LineID, now).Take(&source).Error; err != nil {
				return err
			}
			bindings := tx.Model(&entity.MetricBinding{}).Where("source_id=? AND business_id IN ?", in.SourceID, ids)
			if err := bindings.Select("id", "business_id").Find(&d.Bindings).Error; err != nil {
				return err
			}
			return tx.Where("source_id=? AND binding_id IN (?) AND period IN ? AND state='accepted'", in.SourceID, bindings.Select("id"), []string{in.Period, in.Baseline}).Find(&d.Events).Error
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return &d, directoryError(err)
}
