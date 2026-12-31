package store

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *SalesLineStore) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.SalesLine], error) {
	db := s.db.WithContext(ctx)
	return page[entity.SalesLine](lines(db, a), q, "name,id")
}
func (s *SalesLineStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (entity.SalesLine, error) {
	var v entity.SalesLine
	err := lines(s.db.WithContext(ctx), a).Where("id=?", id).Take(&v).Error
	return v, directoryError(err)
}
func (s *SalesLineStore) Insert(ctx context.Context, v *entity.SalesLine) error {
	return directoryError(s.db.WithContext(ctx).Create(v).Error)
}
func leads(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := db.Model(&entity.SalesLead{}).Where("business_id IN (?)", salesBusinesses(db, a).Select("id"))
	for _, s := range salesScopes(a) {
		if s.All {
			continue
		}
		if s.Self {
			q = q.Where("(org_id IN ? OR owner_id=? OR state='open')", s.OrgIDs, s.ActorID)
		} else {
			q = q.Where("org_id IN ?", s.OrgIDs)
		}
	}
	return q
}
func (s *LeadStore) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.ListResult[entity.SalesLead], error) {
	db := salesFilter(leads(s.db.WithContext(ctx), a), q)
	if q.LineID != nil {
		db = db.Where("line_id=?", *q.LineID)
	}
	if q.OwnerID != nil {
		db = db.Where("owner_id=?", *q.OwnerID)
	}
	return page[entity.SalesLead](db, q.PageQuery, "created_at DESC,id")
}
func (s *LeadStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.LeadView, error) {
	db := s.db.WithContext(ctx)
	var v spec.LeadView
	if err := leads(db, a).Where("id=?", id).Take(&v.Lead).Error; err != nil {
		return nil, directoryError(err)
	}
	if v.Lead.State == "converted" {
		var ids []uuid.UUID
		if err := assignedSales[entity.Opportunity](db, a).Where("lead_id=?", id).Pluck("id", &ids).Error; err != nil {
			return nil, directoryError(err)
		}
		if len(ids) > 0 {
			v.OpportunityID = &ids[0]
		}
	}
	return &v, history(db, "lead", id, v.Lead.Version, &v.History)
}
func (s *LeadStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.SalesLead) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := salesBusiness(tx, a, v.BusinessID)
		if err != nil {
			return err
		}
		if org != v.OrgID {
			return gorm.ErrRecordNotFound
		}
		if v.BatchID != nil {
			var row entity.ImportRow
			batch := tx.Model(&entity.ImportBatch{}).Select("id").Where("org_id=?", org)
			if err := tx.Where("batch_id IN (?)", batch).Where("batch_id=? AND row_no=? AND business_id=? AND result IN ('create','update','skip') AND rollback<>'reverted'", *v.BatchID, *v.RowNo, v.BusinessID).Take(&row).Error; err != nil {
				return err
			}
		}
		var count int64
		if err := tx.Model(&entity.Opportunity{}).Where("business_id=? AND line_id=? AND state IN ('active','paused')", v.BusinessID, v.LineID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return conflict()
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		return salesChange(tx, a, "lead", v.ID, v.Version, "create", v.State, "", v.Source, v)
	}))
}
func saveLead(tx *gorm.DB, a spec.AccessScope, l entity.SalesLead, action, note string) error {
	q := leads(tx, a).Where("id=? AND version=?", l.ID, l.Version-1)
	if err := changed(q.Select("owner_id", "state", "assessment", "resume_when", "round", "version").Updates(&l)); err != nil {
		return err
	}
	return salesChange(tx, a, "lead", l.ID, l.Version, action, l.State, "", note, l)
}
func (s *LeadStore) UpdateVersion(ctx context.Context, a spec.AccessScope, v entity.SalesLead, action, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return saveLead(tx, a, v, action, note) }))
}
