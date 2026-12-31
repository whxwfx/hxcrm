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

type PersonReaderStore struct{ db *gorm.DB }

func NewPersonReader(db *gorm.DB) *PersonReaderStore { return &PersonReaderStore{db} }

type PersonWriterStore struct{ db *gorm.DB }

func NewPersonWriter(db *gorm.DB) *PersonWriterStore { return &PersonWriterStore{db} }

type ContactReaderStore struct{ db *gorm.DB }

func NewContactReader(db *gorm.DB) *ContactReaderStore { return &ContactReaderStore{db} }

type ContactWriterStore struct{ db *gorm.DB }

func NewContactWriter(db *gorm.DB) *ContactWriterStore { return &ContactWriterStore{db} }

func (s *PersonReaderStore) List(ctx context.Context, a spec.AccessScope, q spec.DirectoryQuery) (*spec.ListResult[entity.Person], error) {
	query := visible[entity.Person](s.db.WithContext(ctx), a)
	if q.Search != "" {
		query = query.Where("strpos(name,?)>0", q.Search)
	}
	return page[entity.Person](query, q.PageQuery, "id")
}

func (s *PersonReaderStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.PersonView, error) {
	db := s.db.WithContext(ctx)
	var v spec.PersonView
	if err := visible[entity.Person](db, a).Where("id=?", id).Take(&v.Person).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := affiliations(db, a).Where("person_id=?", id).Order("start_date DESC").Find(&v.Affiliations).Error; err != nil {
		return nil, directoryError(err)
	}
	return &v, loadRoles(db, v.Affiliations, &v.Roles)
}

func (s *PersonWriterStore) Insert(ctx context.Context, v *entity.Person) error {
	return directoryError(s.db.WithContext(ctx).Create(v).Error)
}

func (s *PersonWriterStore) InsertAffiliation(ctx context.Context, a spec.AccessScope, v *entity.Affiliation) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := lockBusiness(tx, a, v.BusinessID)
		if err != nil {
			return err
		}
		var p entity.Person
		if err := visible[entity.Person](tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND org_id=?", v.PersonID, org).Take(&p).Error; err != nil {
			return err
		}
		query := tx.Model(&entity.Affiliation{}).Where("person_id=? AND business_id=? AND department=? AND title=?", v.PersonID, v.BusinessID, v.Department, v.Title).
			Where("(end_date IS NULL OR end_date>?)", v.StartDate)
		return insertPeriod(tx, query, v.EndDate, v)
	}))
}

func (s *PersonWriterStore) SetAffiliationEnd(ctx context.Context, a spec.AccessScope, id uuid.UUID, end time.Time) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		var link entity.Affiliation
		if err := affiliations(db, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND start_date < ? AND end_date IS NULL", id, end).Take(&link).Error; err != nil {
			return err
		}
		if err := changed(db.Model(&link).Updates(map[string]any{"end_date": end, "ended_by": a.ActorID})); err != nil {
			return err
		}
		// 仅取消该主体在最后一个有效任职结束后的通信。
		now := time.Now().UTC().Truncate(24 * time.Hour)
		remaining := db.Model(&entity.Affiliation{}).Select("1").Where("person_id=? AND business_id=?", link.PersonID, link.BusinessID).
			Where("start_date<=? AND (end_date IS NULL OR end_date>GREATEST(?::date,(crm_communications.due_at AT TIME ZONE 'UTC')::date))", now, now)
		q := db.Where("business_id=? AND person_id=?", link.BusinessID, link.PersonID).Where("NOT EXISTS (?)", remaining)
		return cancelCommunications(db, a, q, "departure")
	}))
}

func activeLinks(db *gorm.DB, a spec.AccessScope, day time.Time) *gorm.DB {
	return affiliations(db, a).Where("start_date <= ? AND (end_date IS NULL OR end_date > ?)", day, day)
}

func (s *PersonWriterStore) InsertRole(ctx context.Context, a spec.AccessScope, v *entity.DecisionRole) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var link entity.Affiliation
		if err := activeLinks(tx, a, time.Now().UTC()).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", v.AffiliationID).Take(&link).Error; err != nil {
			return err
		}
		return tx.Create(v).Error
	}))
}

func (s *ContactReaderStore) List(ctx context.Context, a spec.AccessScope, q spec.ContactQuery) ([]entity.Contact, error) {
	db := s.db.WithContext(ctx)
	var p entity.Person
	if err := visible[entity.Person](db, a).Where("id=?", q.PersonID).Take(&p).Error; err != nil {
		return nil, directoryError(err)
	}
	if q.AffiliationID != nil {
		var link entity.Affiliation
		if err := activeLinks(db, a, q.At).Where("person_id=? AND id=?", q.PersonID, *q.AffiliationID).Take(&link).Error; err != nil {
			return nil, directoryError(err)
		}
	}
	var rows []entity.Contact
	err := db.Where("person_id=? AND purpose=? AND expires_at>?", q.PersonID, q.Purpose, q.At).Order("preferred DESC,id").Find(&rows).Error
	return rows, directoryError(err)
}

func (s *ContactWriterStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.Contact) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p entity.Person
		if err := visible[entity.Person](tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", v.PersonID).Take(&p).Error; err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&entity.Contact{}).Where("person_id=? AND channel=? AND value=? AND purpose=? AND expires_at>?", v.PersonID, v.Channel, v.Value, v.Purpose, time.Now()).Count(&n).Error; err != nil {
			return err
		}
		if n != 0 {
			return conflict()
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		return appendPreference(tx, a, v)
	}))
}

func appendPreference(tx *gorm.DB, a spec.AccessScope, c *entity.Contact) error {
	return tx.Create(&entity.ContactPreference{ContactID: c.ID, Version: c.Version, Preferred: c.Preferred, Refused: c.Refused, ActorID: a.ActorID, RequestID: a.RequestID}).Error
}

func (s *ContactWriterStore) UpdatePreference(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.PreferenceInput) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		var c entity.Contact
		err := changed(db.Model(&c).Clauses(clause.Returning{}).Where("person_id IN (?)", visible[entity.Person](db, a).Select("id")).
			Where("id=? AND version=? AND expires_at>? AND NOT refused", id, in.Version, time.Now()).
			Updates(map[string]any{"preferred": in.Preferred, "refused": in.Refused, "version": in.Version + 1}))
		if err != nil {
			return err
		}
		if c.Refused {
			if err := cancelPending(db, a, "contact_id=?", c.ID, "refused"); err != nil {
				return err
			}
		}
		return appendPreference(db, a, &c)
	}))
}
