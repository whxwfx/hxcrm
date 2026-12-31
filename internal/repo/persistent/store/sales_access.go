package store

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func salesScopes(a spec.AccessScope) []spec.AccessScope {
	if a.Read != nil {
		return []spec.AccessScope{a, *a.Read}
	}
	return []spec.AccessScope{a}
}
func salesBusinesses(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	if a.Directory == nil {
		return db.Model(&entity.Business{}).Where("FALSE")
	}
	return businesses(db, *a.Directory)
}
func salesBusiness(tx *gorm.DB, a spec.AccessScope, id uuid.UUID) (uuid.UUID, error) {
	if a.Directory == nil {
		return uuid.Nil, gorm.ErrRecordNotFound
	}
	org, err := lockBusiness(tx, *a.Directory, id)
	if err != nil {
		return uuid.Nil, err
	}
	for _, scope := range salesScopes(a) {
		if !scope.All && !scope.Self && !slices.Contains(scope.OrgIDs, org) {
			return uuid.Nil, gorm.ErrRecordNotFound
		}
	}
	return org, nil
}
func lines(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := db.Model(&entity.SalesLine{})
	for _, s := range salesScopes(a) {
		if s.All {
			continue
		}
		if s.Self {
			q = q.Where("(org_id IN ? OR org_id IN (?))", s.OrgIDs, salesBusinesses(db, a).Select("org_id"))
		} else {
			q = q.Where("org_id IN ?", s.OrgIDs)
		}
	}
	return q
}
func checkLine(tx *gorm.DB, org, id uuid.UUID) error {
	var l entity.SalesLine
	return tx.Where("id=? AND org_id=?", id, org).Take(&l).Error
}

// 主责及接收状态只读 M01。协作权限限于当前责任对象，不能通过沟通记录扩散。
func salesAssignments(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	q := db.Model(&entity.Responsibility{})
	for _, s := range salesScopes(a) {
		if s.All {
			continue
		}
		if s.Self {
			member := db.Model(&entity.SalesMember{}).Select("responsibility_id").Where("user_id=?", s.ActorID)
			q = q.Where("(org_id IN ? OR (status='assigned' AND (owner_id=? OR id IN (?))))", s.OrgIDs, s.ActorID, member)
		} else {
			q = q.Where("org_id IN ?", s.OrgIDs)
		}
	}
	return q
}
func assignedSales[T any](db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return db.Model(new(T)).Where("business_id IN (?)", salesBusinesses(db, a).Select("id")).
		Where("responsibility_id IN (?)", salesAssignments(db, a).Select("id")).Preload("Assignment")
}
func lockAssignment(tx *gorm.DB, a spec.AccessScope, r entity.Responsibility) error {
	var current entity.Responsibility
	err := salesAssignments(tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", r.ID).Take(&current).Error
	if err != nil {
		return err
	}
	if current.Status != entity.Assigned || current.Version != r.Version {
		return conflict()
	}
	return nil
}
func registerSales(tx *gorm.DB, a spec.AccessScope, kind string, id, org, owner uuid.UUID) (uuid.UUID, error) {
	r := entity.Responsibility{ID: uuid.New(), ResourceType: kind, ResourceID: id, OrgID: org, OwnerID: &owner, CreatedBy: a.ActorID, Status: entity.Assigned, Version: 1}
	if err := tx.Create(&r).Error; err != nil {
		return uuid.Nil, err
	}
	return r.ID, appendChanges(tx, a, []entity.Responsibility{r}, "register")
}
func salesChange(tx *gorm.DB, a spec.AccessScope, kind string, id uuid.UUID, version int64, action, state, stage, note string, snapshot any) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	return tx.Create(&entity.SalesChange{ResourceType: kind, ResourceID: id, Version: version, Action: action, State: state, Stage: stage, Note: note, ActorID: a.ActorID, RequestID: a.RequestID, Snapshot: payload}).Error
}
func history(db *gorm.DB, kind string, id uuid.UUID, version int64, dst *[]entity.SalesChange) error {
	return directoryError(db.Omit("snapshot").Where("resource_type=? AND resource_id=? AND version<=?", kind, id, version).Order("version").Find(dst).Error)
}

func salesFilter(db *gorm.DB, q spec.SalesQuery) *gorm.DB {
	if q.BusinessID != nil {
		db = db.Where("business_id=?", *q.BusinessID)
	}
	if q.State != "" {
		db = db.Where("state=?", q.State)
	}
	return db
}
func byOwner(db, query *gorm.DB, id *uuid.UUID) *gorm.DB {
	if id != nil {
		query = query.Where("responsibility_id IN (?)", db.Model(&entity.Responsibility{}).Select("id").Where("owner_id=?", *id))
	}
	return query
}
func members(db *gorm.DB, id uuid.UUID, dst *[]uuid.UUID) error {
	return directoryError(db.Model(&entity.SalesMember{}).Where("responsibility_id=?", id).Order("user_id").Pluck("user_id", dst).Error)
}
func (s *SalesMemberStore) SetMember(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.CollaborationInput) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var r entity.Responsibility
		targets := salesAssignments(tx, a).Where("id=? AND status='assigned'", id)
		if !a.All {
			targets = targets.Where("org_id IN ?", a.OrgIDs)
		}
		if err := targets.Where("(id IN (?) OR id IN (?))", assignedSales[entity.Opportunity](tx, a).Select("responsibility_id"), assignedSales[entity.Customer](tx, a).Select("responsibility_id")).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&r).Error; err != nil {
			return err
		}
		return changeMember(tx, a, r, in)
	}))
}
func changeMember(tx *gorm.DB, a spec.AccessScope, r entity.Responsibility, in spec.CollaborationInput) error {
	id := r.ID
	if r.Version != in.Version || *r.OwnerID == in.UserID {
		return conflict()
	}
	change := "grant"
	member := entity.SalesMember{ResponsibilityID: id, UserID: in.UserID, ActorID: a.ActorID, RequestID: a.RequestID}
	if in.Remove {
		change = "revoke"
		if err := changed(tx.Where("responsibility_id=? AND user_id=?", id, in.UserID).Delete(&entity.SalesMember{})); err != nil {
			return err
		}
	} else if err := tx.Create(&member).Error; err != nil {
		return err
	}
	return salesChange(tx, a, "membership", uuid.New(), 1, change, "", "", "", member)
}
