package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type BusinessReaderStore struct{ db *gorm.DB }

func NewBusinessReader(db *gorm.DB) *BusinessReaderStore { return &BusinessReaderStore{db} }

type BusinessWriterStore struct{ db *gorm.DB }

func NewBusinessWriter(db *gorm.DB) *BusinessWriterStore { return &BusinessWriterStore{db} }

type LocationReaderStore struct{ db *gorm.DB }

func NewLocationReader(db *gorm.DB) *LocationReaderStore { return &LocationReaderStore{db} }

type LocationWriterStore struct{ db *gorm.DB }

func NewLocationWriter(db *gorm.DB) *LocationWriterStore { return &LocationWriterStore{db} }

func directoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ecode.E("directory", ecode.ErrCodeNotFound, "", nil)
	}
	return ecode.Adopt("directory", err)
}

func conflict() error { return ecode.E("directory", ecode.ErrCodeConflict, "", nil) }

func changed(result *gorm.DB) error {
	if result.Error != nil {
		return directoryError(result.Error)
	}
	if result.RowsAffected != 1 {
		return conflict()
	}
	return nil
}

func visible[T any](db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return scoped(db.Model(new(T)), a)
}

func businesses(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return visible[entity.Business](db, a).Where("status <> ?", "rolled_back")
}

func businessIDs(db *gorm.DB, a spec.AccessScope) *gorm.DB { return businesses(db, a).Select("id") }

func affiliations(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return db.Model(&entity.Affiliation{}).Where("person_id IN (?) AND business_id IN (?)", visible[entity.Person](db, a).Select("id"), businessIDs(db, a))
}

func loadRoles(db *gorm.DB, links []entity.Affiliation, dst *[]entity.DecisionRole) error {
	ids := make([]uuid.UUID, 0, len(links))
	for _, link := range links {
		ids = append(ids, link.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	return directoryError(db.Where("affiliation_id IN ?", ids).Order("created_at").Find(dst).Error)
}

func (s *BusinessReaderStore) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.ListResult[entity.Business], error) {
	db := s.db.WithContext(ctx)
	query := businesses(db, a)
	if q.Search != "" {
		// strpos 将通配符当作普通文本，并保留历史名称检索。
		former := db.Model(&entity.BusinessRevision{}).Select("business_id").Where("strpos(lower(name),lower(?)) > 0", q.Search)
		query = query.Where("(id IN (?) OR code = ?)", former, strings.ToUpper(q.Search))
	}
	return page[entity.Business](query, q.PageQuery, "id")
}

func (s *BusinessReaderStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.BusinessView, error) {
	db := s.db.WithContext(ctx)
	var v spec.BusinessView
	if err := businesses(db, a).Where("id = ?", id).Take(&v.Business).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := db.Where("business_id = ?", id).Order("version DESC").Find(&v.Revisions).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := db.Where("business_id = ?", id).Order("valid_from DESC").Find(&v.Qualifications).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := db.Where("business_id = ? AND location_id IN (?)", id, visible[entity.Location](db, a).Select("id")).Order("start_date DESC").Find(&v.Operations).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := affiliations(db, a).Where("business_id = ?", id).Order("start_date DESC").Find(&v.Affiliations).Error; err != nil {
		return nil, directoryError(err)
	}
	return &v, loadRoles(db, v.Affiliations, &v.Roles)
}

func (s *BusinessWriterStore) Insert(ctx context.Context, b *entity.Business, r *entity.BusinessRevision) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(b).Error; err != nil {
			return err
		}
		return tx.Create(r).Error
	}))
}

func (s *BusinessWriterStore) UpdateVersion(ctx context.Context, a spec.AccessScope, b entity.Business, r entity.BusinessRevision) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := businesses(tx, a).Where("id = ? AND version = ? AND status = 'active'", b.ID, b.Version-1).
			Select("name", "phone_locked", "address_locked", "phone", "address", "version", "status", "updated_at").Updates(&b)
		if err := changed(res); err != nil {
			return err
		}
		if b.Status == "cancelled" {
			// 注销日统一封存未结束的关联。拒绝产生空期间或把未来计划倒写成历史。
			day := time.Now().UTC().Truncate(24 * time.Hour)
			if err := closeBusinessRelations(tx, a, b.ID, day); err != nil {
				return err
			}
			for _, model := range []any{&entity.Operation{}, &entity.Affiliation{}} {
				var n int64
				if err := tx.Model(model).Where("business_id=? AND start_date >= ?", b.ID, day).Count(&n).Error; err != nil {
					return err
				}
				if n > 0 {
					return conflict()
				}
				if err := tx.Model(model).Where("business_id=? AND (end_date IS NULL OR end_date > ?)", b.ID, day).Updates(map[string]any{"end_date": day, "ended_by": a.ActorID}).Error; err != nil {
					return err
				}
			}
		}
		return tx.Create(&r).Error
	}))
}

// 主体先加锁，确保添加引用和注销、批次回退串行。
func lockBusiness(tx *gorm.DB, a spec.AccessScope, id uuid.UUID) (uuid.UUID, error) {
	var b entity.Business
	err := businesses(tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND status='active'", id).Take(&b).Error
	return b.OrgID, err
}

func (s *BusinessWriterStore) InsertQualification(ctx context.Context, a spec.AccessScope, v *entity.Qualification) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockBusiness(tx, a, v.BusinessID); err != nil {
			return err
		}
		return tx.Create(v).Error
	}))
}

func (s *LocationReaderStore) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.ListResult[entity.Location], error) {
	query := visible[entity.Location](s.db.WithContext(ctx), a)
	if q.Search != "" {
		query = query.Where("(strpos(name,?)>0 OR strpos(address,?)>0)", q.Search, q.Search)
	}
	return page[entity.Location](query, q.PageQuery, "id")
}

func (s *LocationReaderStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.LocationView, error) {
	db := s.db.WithContext(ctx)
	var v spec.LocationView
	if err := visible[entity.Location](db, a).Where("id=?", id).Take(&v.Location).Error; err != nil {
		return nil, directoryError(err)
	}
	err := db.Where("location_id=? AND business_id IN (?)", id, businessIDs(db, a)).Order("start_date DESC").Find(&v.Operations).Error
	return &v, directoryError(err)
}

func (s *LocationWriterStore) Insert(ctx context.Context, l *entity.Location) error {
	return directoryError(s.db.WithContext(ctx).Create(l).Error)
}

func (s *LocationWriterStore) InsertOperation(ctx context.Context, a spec.AccessScope, v *entity.Operation) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := lockBusiness(tx, a, v.BusinessID)
		if err != nil {
			return err
		}
		var loc entity.Location
		if err := visible[entity.Location](tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND org_id=?", v.LocationID, org).Take(&loc).Error; err != nil {
			return err
		}
		query := tx.Model(&entity.Operation{}).Where("location_id=? AND (end_date IS NULL OR end_date>?)", v.LocationID, v.StartDate)
		return insertPeriod(tx, query, v.EndDate, v)
	}))
}

func insertPeriod(tx, query *gorm.DB, until *time.Time, row any) error {
	if until != nil {
		query = query.Where("start_date < ?", *until)
	}
	var n int64
	if err := query.Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return conflict()
	}
	return tx.Create(row).Error
}

func (s *LocationWriterStore) SetOperationEnd(ctx context.Context, a spec.AccessScope, id uuid.UUID, end time.Time) error {
	db := s.db.WithContext(ctx)
	return changed(db.Model(&entity.Operation{}).
		Where("location_id IN (?) AND business_id IN (?)", visible[entity.Location](db, a).Select("id"), businessIDs(db, a)).
		Where("id=? AND start_date < ? AND end_date IS NULL", id, end).
		Updates(map[string]any{"end_date": end, "ended_by": a.ActorID}))
}
