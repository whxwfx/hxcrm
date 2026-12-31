package store

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ProductStore) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.ListResult[entity.Product], error) {
	db := s.db.WithContext(ctx)
	query := db.Model(&entity.Product{}).Where("line_id IN (?)", lines(db, a).Select("id"))
	if q.LineID != nil {
		query = query.Where("line_id=?", q.LineID)
	}
	return page[entity.Product](query, q.PageQuery, "created_at DESC,id")
}

func (s *ProductStore) Insert(ctx context.Context, a spec.AccessScope, p *entity.Product) error {
	db := s.db.WithContext(ctx)
	if err := checkLine(db, p.OrgID, p.LineID); err != nil {
		return directoryError(err)
	}
	return directoryError(db.Create(p).Error)
}

func (s *QuoteStore) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.ListResult[entity.Quote], error) {
	return page[entity.Quote](commerceFilter(quoteRows(s.db.WithContext(ctx), a), q), q.PageQuery, "created_at DESC,id")
}

func (s *QuoteStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.QuoteView, error) {
	db := s.db.WithContext(ctx)
	var v spec.QuoteView
	if err := quoteRows(db, a).Where("id=?", id).Take(&v.Quote).Error; err != nil {
		return nil, directoryError(err)
	}
	return &v, directoryError(db.Where("quote_id=?", id).Order("product_id").Find(&v.Items).Error)
}

func (s *QuoteStore) Insert(ctx context.Context, a spec.AccessScope, v *spec.QuoteView) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := &v.Quote
		org, err := salesBusiness(tx, a, q.BusinessID)
		if err != nil {
			return err
		}
		q.OrgID = org
		if q.OpportunityID != nil {
			var o entity.Opportunity
			if err := assignedSales[entity.Opportunity](tx, *a.Sales).Where("id=? AND business_id=? AND line_id=?", q.OpportunityID, q.BusinessID, q.LineID).Take(&o).Error; err != nil {
				return err
			}
		}
		if q.PreviousID != nil {
			var prev entity.Quote
			if err := quoteRows(tx, a).Where("id=? AND business_id=? AND line_id=? AND opportunity_id IS NOT DISTINCT FROM ?", q.PreviousID, q.BusinessID, q.LineID, q.OpportunityID).Take(&prev).Error; err != nil {
				return err
			}
			q.Revision = prev.Revision + 1
		}
		for i := range v.Items {
			x := &v.Items[i]
			var p entity.Product
			if err := tx.Where("id=? AND org_id=? AND line_id=?", x.ProductID, org, q.LineID).Take(&p).Error; err != nil {
				return err
			}
			if i != 0 && q.Currency != p.Currency {
				return conflict()
			}
			x.ProductName, x.Unit, q.Currency = p.Name, p.Unit, p.Currency
		}
		if err := tx.Create(q).Error; err != nil {
			return err
		}
		return tx.Create(&v.Items).Error
	}))
}
