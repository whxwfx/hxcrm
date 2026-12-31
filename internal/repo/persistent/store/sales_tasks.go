package store

import (
	"context"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func tasksFor(db *gorm.DB, a spec.AccessScope, personal bool) *gorm.DB {
	q := assignedSales[entity.SalesTask](db, a).Where("(activity_id IS NULL OR activity_id IN (?))", activities(db, a, true).Select("id"))
	if a.Contact == nil {
		q = q.Where("contact_id IS NULL")
	} else {
		people := visible[entity.Person](db, *a.Contact).Select("id").Where("id IN (?)", visible[entity.Person](db, *a.Directory).Select("id"))
		contacts := db.Model(&entity.Contact{}).Select("id").Where("person_id IN (?)", people)
		q = q.Where("(contact_id IS NULL OR contact_id IN (?))", contacts)
	}
	if personal {
		owner := db.Model(&entity.Responsibility{}).Select("id").Where("status='assigned' AND owner_id=?", a.ActorID)
		q = q.Where("responsibility_id IN (?)", owner)
	}
	return q
}
func allowedContact(db *gorm.DB, a spec.AccessScope, now time.Time) *gorm.DB {
	links := activeLinks(db, *a.Directory, now.UTC().Truncate(24*time.Hour)).Where("business_id=crm_sales_tasks.business_id").
		Where("end_date IS NULL OR end_date>(crm_sales_tasks.due_at AT TIME ZONE 'UTC')::date").Select("person_id")
	return db.Model(&entity.Contact{}).Select("id").Where("person_id IN (?) AND purpose=crm_sales_tasks.purpose AND NOT refused AND expires_at>GREATEST(?,crm_sales_tasks.due_at)", links, now)
}
func contactAllowed(tx *gorm.DB, a spec.AccessScope, t entity.SalesTask) error {
	if t.ContactID == nil {
		return nil
	}
	if a.Contact == nil {
		return ecode.E("TaskContact", ecode.ErrCodeForbidden, "", nil)
	}
	now := time.Now().UTC()
	people := visible[entity.Person](tx, *a.Contact).Select("id")
	var c entity.Contact
	err := tx.Where("id=? AND purpose=? AND person_id IN (?) AND NOT refused AND expires_at>?", *t.ContactID, t.Purpose, people, now).
		Clauses(clause.Locking{Strength: "SHARE"}).Take(&c).Error
	if err != nil {
		return err
	}
	if !t.DueAt.Before(c.ExpiresAt) {
		return conflict()
	}
	var link entity.Affiliation
	return activeLinks(tx, *a.Directory, now.Truncate(24*time.Hour)).Clauses(clause.Locking{Strength: "SHARE"}).
		Where("person_id=? AND business_id=? AND (end_date IS NULL OR end_date>?)", c.PersonID, t.BusinessID, t.DueAt.UTC().Truncate(24*time.Hour)).Take(&link).Error
}

func (s *SalesTaskStore) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.ListResult[entity.SalesTask], error) {
	db := s.db.WithContext(ctx)
	query := byOwner(db, salesFilter(tasksFor(db, a, q.Personal), q), q.OwnerID)
	if q.ActivityID != nil {
		query = query.Where("activity_id=?", *q.ActivityID)
	}
	if q.Kind != "" {
		query = query.Where("kind=?", q.Kind)
	}
	if q.From != nil {
		query = query.Where("due_at>=?", q.From)
	}
	if q.Until != nil {
		query = query.Where("due_at<?", q.Until)
	}
	if q.Overdue {
		query = query.Where("state IN ('open','doing') AND due_at<?", time.Now())
	}
	if q.Personal && q.State == "" {
		query = query.Where("state IN ('open','doing')")
	}
	return page[entity.SalesTask](query, q.PageQuery, "due_at,id")
}
func (s *SalesTaskStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.SalesTaskView, error) {
	db := s.db.WithContext(ctx)
	var v spec.SalesTaskView
	if err := tasksFor(db, a, false).Where("id=?", id).Take(&v.Task).Error; err != nil {
		return nil, directoryError(err)
	}
	return &v, history(db, "task", id, v.Task.Version, &v.History)
}
func (s *SalesTaskStore) Insert(ctx context.Context, a spec.AccessScope, t *entity.SalesTask) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := salesBusiness(tx, a, t.BusinessID)
		if err != nil {
			return err
		}
		if t.ActivityID != nil {
			var act entity.Activity
			if err := activities(tx, a, true).Where("id=? AND business_id=?", *t.ActivityID, t.BusinessID).Take(&act).Error; err != nil {
				return err
			}
		}
		if err := contactAllowed(tx, a, *t); err != nil {
			return err
		}
		t.ResponsibilityID, err = registerSales(tx, a, "task", t.ID, org, a.ActorID)
		if err != nil {
			return err
		}
		if err := tx.Omit("Assignment").Create(t).Error; err != nil {
			return err
		}
		return salesChange(tx, a, "task", t.ID, 1, "create", t.State, "", "", t)
	}))
}
func (s *SalesTaskStore) UpdateVersion(ctx context.Context, a spec.AccessScope, t entity.SalesTask, action, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAssignment(tx, a, t.Assignment); err != nil {
			return err
		}
		if action != "cancel" {
			if err := contactAllowed(tx, a, t); err != nil {
				return err
			}
		}
		if err := changed(tasksFor(tx, a, true).Where("id=? AND version=?", t.ID, t.Version-1).Select("state", "version").Updates(&t)); err != nil {
			return err
		}
		return salesChange(tx, a, "task", t.ID, t.Version, action, t.State, "", note, t)
	}))
}
