package store

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func orgRows(q *gorm.DB, grants ...*spec.AccessScope) *gorm.DB {
	for _, g := range grants {
		if g != nil && !g.All {
			q = q.Where("org_id IN ?", g.OrgIDs)
		}
	}
	return q
}

func commerceFilter(db *gorm.DB, q spec.CommerceQuery) *gorm.DB {
	if q.LineID != nil {
		db = db.Where("line_id=?", q.LineID)
	}
	return salesFilter(db, spec.SalesQuery{BusinessID: q.BusinessID, State: q.State})
}

func quoteRows(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := db.Model(&entity.Quote{}).Where("business_id IN (?)", salesBusinesses(db, a).Select("id"))
	for _, s := range salesScopes(a) {
		q = scoped(q, s)
	}
	return q
}

func contractRows(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := assignedSales[entity.Contract](db, a)
	if a.Directory == nil {
		return q.Where("FALSE")
	}
	hidden := db.Model(&entity.ContractParty{}).Select("contract_id").Where("business_id NOT IN (?)", salesBusinesses(db, a).Select("id"))
	hiddenSites := db.Model(&entity.ContractSite{}).Select("contract_id").Where("location_id NOT IN (?)", visible[entity.Location](db, *a.Directory).Select("id"))
	return q.Where("id NOT IN (?) AND id NOT IN (?)", hidden, hiddenSites)
}

func cooperationRows(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := assignedSales[entity.Cooperation](db, a)
	if a.Directory == nil {
		return q.Where("FALSE")
	}
	return q.Where("id NOT IN (?)", db.Model(&entity.Rollout{}).Select("cooperation_id").Where("location_id NOT IN (?)", visible[entity.Location](db, *a.Directory).Select("id")))
}

func currentSite(tx *gorm.DB, a spec.AccessScope, biz, location uuid.UUID) (entity.ContractSite, error) {
	var l entity.Location
	var op entity.Operation
	if err := visible[entity.Location](tx, *a.Directory).Where("id=? AND org_id IN (?)", location, salesBusinesses(tx, a).Select("org_id").Where("id=?", biz)).Take(&l).Error; err != nil {
		return entity.ContractSite{}, err
	}
	day := time.Now().UTC().Format("2006-01-02")
	err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("business_id=? AND location_id=? AND start_date<=? AND (end_date IS NULL OR end_date>?)", biz, location, day, day).Take(&op).Error
	return entity.ContractSite{LocationID: l.ID, OperationID: op.ID, Name: l.Name, Address: l.Address}, err
}
