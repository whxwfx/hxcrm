package store

import (
	"context"
	"reflect"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type CommunicationStore struct{ db *gorm.DB }

func NewCommunicationStore(db *gorm.DB) *CommunicationStore { return &CommunicationStore{db} }

type RuleStore struct{ db *gorm.DB }

func NewRuleStore(db *gorm.DB) *RuleStore { return &RuleStore{db} }

type CallStore struct{ db *gorm.DB }

func NewCallStore(db *gorm.DB) *CallStore { return &CallStore{db} }

type PilotQueue struct{ db *gorm.DB }

func NewPilotQueue(db *gorm.DB) *PilotQueue { return &PilotQueue{db} }

func pilotLog(tx *gorm.DB, a spec.AccessScope, kind string, id uuid.UUID, version int64, action, state, note string) error {
	return tx.Create(&entity.PilotChange{ID: uuid.New(), ResourceID: id, Kind: kind, Version: version, Action: action, State: state, Note: note, ActorID: a.ActorID, RequestID: a.RequestID}).Error
}

func commRows(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := db.Model(&entity.Communication{}).Where("business_id IN (?)", businesses(db, *a.Directory).Select("id")).
		Where("person_id IN (?)", visible[entity.Person](db, *a.Directory).Select("id")).
		Where("person_id IN (?)", visible[entity.Person](db, *a.Contact).Select("id"))
	for _, s := range salesScopes(a) {
		q = scoped(q, s)
	}
	return q
}
func commGet(db *gorm.DB, a spec.AccessScope, id uuid.UUID) (*entity.Communication, error) {
	var v entity.Communication
	err := commRows(db, a).Where("id=?", id).Take(&v).Error
	return &v, err
}

// 通信只可在当前有效任职和明确许可的渠道、用途内发起。
func contactFor(tx *gorm.DB, a spec.AccessScope, v *entity.Communication) (*entity.Contact, error) {
	var b entity.Business
	if err := businesses(tx, *a.Directory).Where("id=? AND status='active'", v.BusinessID).Take(&b).Error; err != nil {
		return nil, err
	}
	for _, s := range salesScopes(a) {
		if !s.All && !(s.Self && v.OwnerID == a.ActorID) && !slices.Contains(s.OrgIDs, b.OrgID) {
			return nil, gorm.ErrRecordNotFound
		}
	}
	var c entity.Contact
	at := time.Now().UTC()
	if v.DueAt.After(at) {
		at = v.DueAt.UTC()
	}
	q := tx.Where("person_id IN (?)", visible[entity.Person](tx, *a.Contact).Select("id"))
	if err := q.Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND channel=? AND purpose=? AND NOT refused AND expires_at>?", v.ContactID, v.Channel, v.Purpose, at).Take(&c).Error; err != nil {
		return nil, err
	}
	var link entity.Affiliation
	if err := activeLinks(tx, *a.Directory, time.Now().UTC().Truncate(24*time.Hour)).Clauses(clause.Locking{Strength: "SHARE"}).
		Where("person_id=? AND business_id=? AND (end_date IS NULL OR end_date>?)", c.PersonID, v.BusinessID, at.Truncate(24*time.Hour)).Take(&link).Error; err != nil {
		return nil, err
	}
	if v.PersonID != uuid.Nil && v.PersonID != c.PersonID {
		return nil, conflict()
	}
	v.PersonID, v.OrgID = c.PersonID, b.OrgID
	return &c, nil
}

func (s *CommunicationStore) Candidates(ctx context.Context, a spec.AccessScope, in spec.CallerInput) ([]spec.CallerView, error) {
	db := s.db.WithContext(ctx)
	people := visible[entity.Person](db, *a.Contact).Select("id")
	links := activeLinks(db, *a.Directory, time.Now().UTC().Truncate(24*time.Hour)).Select("person_id,business_id")
	var list []spec.CallerView
	q := db.Table("crm_contacts c").Joins("JOIN (?) f ON f.person_id=c.person_id", links).
		Joins("JOIN crm_people p ON p.id=c.person_id").Joins("JOIN crm_businesses b ON b.id=f.business_id AND b.status='active'").
		Where("c.person_id IN (?) AND c.channel='phone' AND c.value=? AND c.purpose=? AND NOT c.refused AND c.expires_at>?", people, in.Value, in.Purpose, time.Now())
	for _, g := range salesScopes(a) {
		q = q.Where("p.id IN (?)", visible[entity.Person](db, g).Select("id"))
	}
	err := q.Distinct("c.id AS contact_id,c.person_id,f.business_id,p.name").Limit(50).Scan(&list).Error
	return list, directoryError(err)
}
func (s *CommunicationStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.Communication, error) {
	v, err := commGet(s.db.WithContext(ctx), a, id)
	return v, directoryError(err)
}
func (s *CommunicationStore) List(ctx context.Context, a spec.AccessScope) ([]entity.Communication, error) {
	var rows []entity.Communication
	err := commRows(s.db.WithContext(ctx), a).Order("created_at DESC,id").Limit(100).Find(&rows).Error
	return rows, directoryError(err)
}

func insertCommunication(tx *gorm.DB, a spec.AccessScope, v *entity.Communication) error {
	if _, err := contactFor(tx, a, v); err != nil {
		return err
	}
	if v.ParentID != nil {
		parent, err := commGet(tx, a, *v.ParentID)
		if err != nil {
			return err
		}
		if parent.BusinessID != v.BusinessID || parent.PersonID != v.PersonID || parent.Purpose != v.Purpose || parent.State != "received" && parent.State != "sent" {
			return conflict()
		}
	}
	r := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(v)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		var saved entity.Communication
		if err := commRows(tx, a).Where("org_id=? AND account=? AND direction=? AND external_id=?", v.OrgID, v.Account, v.Direction, v.ExternalID).Take(&saved).Error; err != nil {
			return err
		}
		if saved.OwnerID != v.OwnerID || saved.BusinessID != v.BusinessID || saved.ContactID != v.ContactID || saved.Purpose != v.Purpose || saved.Channel != v.Channel || saved.Body != v.Body || !saved.DueAt.Equal(v.DueAt) || !reflect.DeepEqual(saved.ParentID, v.ParentID) || !reflect.DeepEqual(saved.RuleID, v.RuleID) {
			return conflict()
		}
		*v = saved
		return nil
	}
	return pilotLog(tx, a, "session", v.ID, 1, v.Direction, v.State, "")
}
func (s *CommunicationStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.Communication) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return insertCommunication(tx, a, v) }))
}

func updateComm(tx *gorm.DB, a spec.AccessScope, v *entity.Communication, action, note string) error {
	r := tx.Model(&entity.Communication{}).Where("id=? AND version=?", v.ID, v.Version-1).
		Select("state", "result", "receipt", "attempts", "version", "reviewed_by", "updated_at").Updates(v)
	if err := changed(r); err != nil {
		return err
	}
	return pilotLog(tx, a, "session", v.ID, v.Version, action, v.State, note)
}
func (s *CommunicationStore) UpdateVersion(ctx context.Context, a spec.AccessScope, v *entity.Communication, action, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if v.State == "queued" {
			if _, err := contactFor(tx, a, v); err != nil {
				return err
			}
		}
		return updateComm(tx, a, v, action, note)
	}))
}

// 撤回与暂停在同一事务取消全部尚未交付的工作，未知结果只允许对账。
func cancelPending(tx *gorm.DB, a spec.AccessScope, filter string, key uuid.UUID, reason string) error {
	return cancelCommunications(tx, a, tx.Where(filter, key), reason)
}

func cancelCommunications(tx *gorm.DB, a spec.AccessScope, q *gorm.DB, reason string) error {
	var rows []entity.Communication
	if err := q.Clauses(clause.Locking{Strength: "UPDATE"}).Where("state IN ('draft','queued','failed')").Order("id").Find(&rows).Error; err != nil {
		return err
	}
	for i := range rows {
		v := &rows[i]
		v.Version++
		v.State = "cancelled"
		v.Result = reason
		if err := updateComm(tx, a, v, "cancel", reason); err != nil {
			return err
		}
	}
	return nil
}
