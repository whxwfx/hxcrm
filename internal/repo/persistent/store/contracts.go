package store

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ContractStore) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.ListResult[entity.Contract], error) {
	return page[entity.Contract](commerceFilter(contractRows(s.db.WithContext(ctx), a), q), q.PageQuery, "created_at DESC,id")
}

func (s *ContractStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.ContractView, error) {
	db := s.db.WithContext(ctx)
	var v spec.ContractView
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := contractRows(tx, a).Where("id=?", id).Take(&v.Contract).Error; err != nil {
			return err
		}
		for _, r := range []*gorm.DB{
			tx.Where("id=?", v.Contract.QuoteID).Take(&v.Quote.Quote),
			tx.Where("quote_id=?", v.Contract.QuoteID).Order("product_id").Find(&v.Quote.Items),
			tx.Where("contract_id=?", id).Order("business_id").Find(&v.Parties),
			tx.Where("contract_id=?", id).Order("location_id").Find(&v.Sites),
		} {
			if r.Error != nil {
				return r.Error
			}
		}
		return history(tx, "contract", id, v.Contract.Version, &v.History)
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return &v, directoryError(err)
}

func (s *ContractStore) Insert(ctx context.Context, a spec.AccessScope, v *spec.ContractView) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c := &v.Contract
		var q entity.Quote
		if err := quoteRows(tx, a).Where("id=?", c.QuoteID).Take(&q).Error; err != nil {
			return err
		}
		if !q.ValidUntil.After(time.Now()) {
			return conflict()
		}
		c.BusinessID, c.LineID, c.OrgID, c.TotalCents, c.Currency = q.BusinessID, q.LineID, q.OrgID, q.TotalCents, q.Currency
		if c.PreviousID != nil {
			var prev entity.Contract
			if err := contractRows(tx, a).Where("id=? AND business_id=? AND line_id=?", c.PreviousID, c.BusinessID, c.LineID).Take(&prev).Error; err != nil {
				return err
			}
			if c.Kind == "revision" {
				if prev.SignedAt != nil {
					return conflict()
				}
				if prev.State != "rejected" {
					var old entity.Quote
					if err := tx.Where("id=?", prev.QuoteID).Take(&old).Error; err != nil {
						return err
					}
					if old.ValidUntil.After(time.Now()) {
						return conflict()
					}
				}
			} else if prev.SignedAt == nil {
				return conflict()
			}
		}
		included := false
		slices.SortFunc(v.Parties, func(x, y entity.ContractParty) int {
			return strings.Compare(x.BusinessID.String(), y.BusinessID.String())
		})
		for i := range v.Parties {
			p := &v.Parties[i]
			var b entity.Business
			if err := salesBusinesses(tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND org_id=? AND status='active'", p.BusinessID, c.OrgID).Take(&b).Error; err != nil {
				return err
			}
			p.Name, p.Code = b.Name, b.Code
			included = included || p.BusinessID == c.BusinessID
		}
		if !included {
			return conflict()
		}
		for i, x := range v.Sites {
			site, err := currentSite(tx, a, c.BusinessID, x.LocationID)
			if err != nil {
				return err
			}
			site.ContractID = c.ID
			v.Sites[i] = site
		}
		var err error
		c.ResponsibilityID, err = registerSales(tx, a, "contract", c.ID, c.OrgID, a.ActorID)
		if err != nil {
			return err
		}
		if err := tx.Omit("Assignment").Create(c).Error; err != nil {
			return err
		}
		if err := tx.Create(&v.Parties).Error; err != nil {
			return err
		}
		if len(v.Sites) > 0 {
			if err := tx.Create(&v.Sites).Error; err != nil {
				return err
			}
		}
		return salesChange(tx, a, "contract", c.ID, 1, "draft", c.State, c.Kind, "", v)
	}))
}

func (s *ContractStore) UpdateVersion(ctx context.Context, a spec.AccessScope, v *spec.ContractView, action, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c := &v.Contract
		if err := lockAssignment(tx, a, c.Assignment); err != nil {
			return err
		}
		if action == "submit" || action == "approve" || action == "sign" {
			now := time.Now()
			if !v.Quote.Quote.ValidUntil.After(now) || !c.EndAt.After(now) {
				return conflict()
			}
		}
		if action == "sign" {
			for _, p := range v.Parties {
				var b entity.Business
				if err := salesBusinesses(tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND status='active'", p.BusinessID).Take(&b).Error; err != nil {
					return err
				}
				if b.Name != p.Name || b.Code != p.Code {
					return conflict()
				}
			}
			for _, x := range v.Sites {
				site, err := currentSite(tx, a, c.BusinessID, x.LocationID)
				if err != nil {
					return err
				}
				if site.OperationID != x.OperationID {
					return conflict()
				}
			}
		}
		if err := changed(tx.Model(&entity.Contract{}).Where("id=? AND version=?", c.ID, c.Version-1).Select("state", "version", "outstanding", "reviewer_id", "signed_at").Updates(c)); err != nil {
			return err
		}
		if action == "sign" {
			for _, p := range v.Parties {
				if err := changed(tx.Model(&entity.ContractParty{}).Where("contract_id=? AND business_id=? AND signature=''", c.ID, p.BusinessID).Update("signature", p.Signature)); err != nil {
					return err
				}
			}
		}
		return salesChange(tx, a, "contract", c.ID, c.Version, action, c.State, c.Kind, note, []any{c, v.Parties})
	}))
}
