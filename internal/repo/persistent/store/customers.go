package store

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *CustomerStore) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.ListResult[entity.Customer], error) {
	db := s.db.WithContext(ctx)
	query := byOwner(db, salesFilter(assignedSales[entity.Customer](db, a), q), q.OwnerID)
	if q.LineID != nil {
		query = query.Where("id IN (?)", db.Model(&entity.CustomerLine{}).Select("customer_id").Where("line_id=?", *q.LineID))
	}
	return page[entity.Customer](query, q.PageQuery, "created_at DESC,id")
}
func (s *CustomerStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.CustomerView, error) {
	db := s.db.WithContext(ctx)
	var v spec.CustomerView
	if err := assignedSales[entity.Customer](db, a).Where("id=?", id).Take(&v.Customer).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := db.Where("customer_id=?", id).Order("line_id").Find(&v.Lines).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := members(db, v.Customer.ResponsibilityID, &v.Members); err != nil {
		return nil, err
	}
	return &v, history(db, "customer", id, v.Customer.Version, &v.History)
}

// 签约凭证在客户写事务内复核，审计快照只追加合同标识和核验时的版本。
func customerSnapshot(tx *gorm.DB, a spec.AccessScope, c *entity.Customer, line *entity.CustomerLine, verify bool) ([]any, error) {
	data := []any{c, line}
	if !verify || line == nil || line.ProofType != "effective" {
		return data, nil
	}
	if a.Commerce == nil {
		return nil, gorm.ErrRecordNotFound
	}
	var contract entity.Contract
	now := time.Now()
	err := contractRows(tx, *a.Commerce).Select("id", "version").Clauses(clause.Locking{Strength: "SHARE"}).
		Where("business_id=? AND line_id=? AND number=?", c.BusinessID, line.LineID, line.Evidence).
		Where("state='active' AND signed_at IS NOT NULL AND start_at<=? AND end_at>?", now, now).Take(&contract).Error
	if err != nil {
		return nil, err
	}
	return append(data, map[string]any{"contractID": contract.ID, "contractVersion": contract.Version}), nil
}

func (s *CustomerStore) Insert(ctx context.Context, a spec.AccessScope, c *entity.Customer, line *entity.CustomerLine) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := salesBusiness(tx, a, c.BusinessID)
		if err != nil {
			return err
		}
		if !a.All && !slices.Contains(a.OrgIDs, org) {
			return gorm.ErrRecordNotFound
		}
		if err := checkLine(tx, org, line.LineID); err != nil {
			return err
		}
		snapshot, err := customerSnapshot(tx, a, c, line, true)
		if err != nil {
			return err
		}
		c.ResponsibilityID, err = registerSales(tx, a, "customer", c.ID, org, *c.Assignment.OwnerID)
		if err != nil {
			return err
		}
		if err := tx.Omit("Assignment").Create(c).Error; err != nil {
			return err
		}
		if err := tx.Create(line).Error; err != nil {
			return err
		}
		return salesChange(tx, a, "customer", c.ID, 1, "verify", c.State, "", line.Evidence, snapshot)
	}))
}
func (s *CustomerStore) UpdateVersion(ctx context.Context, a spec.AccessScope, c entity.Customer, line *entity.CustomerLine, action, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if action == "verify" {
			org, err := salesBusiness(tx, a, c.BusinessID)
			if err != nil {
				return err
			}
			if err := checkLine(tx, org, line.LineID); err != nil {
				return err
			}
		}
		snapshot, err := customerSnapshot(tx, a, &c, line, action == "verify")
		if err != nil {
			return err
		}
		if err := lockAssignment(tx, a, c.Assignment); err != nil {
			return err
		}
		if err := changed(tx.Model(&entity.Customer{}).Where("id=? AND version=?", c.ID, c.Version-1).Select("tier", "state", "version").Updates(&c)); err != nil {
			return err
		}
		if line != nil && line.State == "ended" {
			var count int64
			if err := tx.Model(&entity.Cooperation{}).Where("customer_id=? AND line_id=? AND state<>'terminated'", c.ID, line.LineID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return conflict()
			}
		}
		if line != nil {
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "customer_id"}, {Name: "line_id"}}, DoUpdates: clause.AssignmentColumns([]string{"state", "proof_type", "evidence", "updated_at"})}).Create(line).Error; err != nil {
				return err
			}
		}
		return salesChange(tx, a, "customer", c.ID, c.Version, action, c.State, "", note, snapshot)
	}))
}
