package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *CooperationStore) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.ListResult[entity.Cooperation], error) {
	return page[entity.Cooperation](commerceFilter(cooperationRows(s.db.WithContext(ctx), a), q), q.PageQuery, "created_at DESC,id")
}

func (s *CooperationStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.CooperationView, error) {
	var v spec.CooperationView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := cooperationRows(tx, a).Where("id=?", id).Take(&v.Cooperation).Error; err != nil {
			return err
		}
		if err := tx.Where("cooperation_id=?", id).Order("location_id").Find(&v.Sites).Error; err != nil {
			return err
		}
		for _, r := range v.Sites {
			if r.LiveAt != nil {
				v.Live++
			}
		}
		if err := members(tx, v.Cooperation.ResponsibilityID, &v.Members); err != nil {
			return err
		}
		return history(tx, "cooperation", id, v.Cooperation.Version, &v.History)
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return &v, directoryError(err)
}

func activeContract(query *gorm.DB, c *entity.Cooperation) error {
	var contract entity.Contract
	now := time.Now()
	return query.Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND business_id=? AND line_id=? AND state='active' AND start_at<=? AND end_at>?", c.ContractID, c.BusinessID, c.LineID, now, now).Take(&contract).Error
}

func (s *CooperationStore) Insert(ctx context.Context, a spec.AccessScope, v *spec.CooperationView) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c := &v.Cooperation
		var customer entity.Customer
		if err := assignedSales[entity.Customer](tx, *a.Sales).Where("id=? AND state='active'", c.CustomerID).Take(&customer).Error; err != nil {
			return err
		}
		org, err := salesBusiness(tx, a, customer.BusinessID)
		if err != nil {
			return err
		}
		if err := lockAssignment(tx, *a.Sales, customer.Assignment); err != nil {
			return err
		}
		c.OrgID, c.BusinessID = org, customer.BusinessID
		var line entity.CustomerLine
		if err := tx.Where("customer_id=? AND line_id=? AND state='active'", c.CustomerID, c.LineID).Take(&line).Error; err != nil {
			return err
		}
		if c.ContractID != nil {
			if err := activeContract(contractRows(tx, a), c); err != nil {
				return err
			}
			c.Basis = "contract"
		} else {
			if line.ProofType != "exception" {
				return conflict()
			}
			c.Basis = "exception: " + line.Evidence
		}
		for i, r := range v.Sites {
			site, err := currentSite(tx, a, c.BusinessID, r.LocationID)
			if err != nil {
				return err
			}
			if c.ContractID != nil {
				var signed entity.ContractSite
				if err := tx.Where("contract_id=? AND location_id=? AND operation_id=?", c.ContractID, r.LocationID, site.OperationID).Take(&signed).Error; err != nil {
					return err
				}
			}
			v.Sites[i].OperationID = site.OperationID
		}
		c.ResponsibilityID, err = registerSales(tx, a, "cooperation", c.ID, org, a.ActorID)
		if err != nil {
			return err
		}
		if err := tx.Omit("Assignment").Create(c).Error; err != nil {
			return err
		}
		if len(v.Sites) > 0 {
			if err := tx.Create(&v.Sites).Error; err != nil {
				return err
			}
		}
		return salesChange(tx, a, "cooperation", c.ID, 1, "register", c.State, "", "", v)
	}))
}

func (s *CooperationStore) UpdateVersion(ctx context.Context, a spec.AccessScope, v *spec.CooperationView, action, note string, location *uuid.UUID) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c := &v.Cooperation
		if err := lockAssignment(tx, a, c.Assignment); err != nil {
			return err
		}
		if err := checkParticipant(tx, a, c.Assignment); err != nil {
			return err
		}
		if location != nil || action == "resume" {
			var line entity.CustomerLine
			if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("customer_id=? AND line_id=? AND state='active'", c.CustomerID, c.LineID).Take(&line).Error; err != nil {
				return err
			}
			if c.ContractID != nil {
				if err := activeContract(tx.Model(&entity.Contract{}), c); err != nil {
					return err
				}
			}
		}
		if err := changed(tx.Model(&entity.Cooperation{}).Where("id=? AND version=?", c.ID, c.Version-1).Select("state", "version", "outstanding", "ended_at").Updates(c)); err != nil {
			return err
		}
		stage := ""
		if location != nil {
			stage = location.String()
			site, err := currentSite(tx, a, c.BusinessID, *location)
			if err != nil {
				return err
			}
			for _, r := range v.Sites {
				if r.LocationID == *location {
					if r.OperationID != site.OperationID {
						return conflict()
					}
					if err := changed(tx.Model(&entity.Rollout{}).Where("cooperation_id=? AND location_id=?", c.ID, location).Select("installed_at", "trained_at", "live_at").Updates(&r)); err != nil {
						return err
					}
				}
			}
		}
		return salesChange(tx, a, "cooperation", c.ID, c.Version, action, c.State, stage, note, []any{c, v.Sites})
	}))
}

func (s *CooperationStore) SetMember(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.TeamInput) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c entity.Cooperation
		if err := cooperationRows(tx, a).Where("id=? AND state<>'terminated'", id).Take(&c).Error; err != nil {
			return err
		}
		if err := lockAssignment(tx, a, c.Assignment); err != nil {
			return err
		}
		if *c.Assignment.OwnerID != a.ActorID {
			return gorm.ErrRecordNotFound
		}
		return changeMember(tx, a, c.Assignment, spec.CollaborationInput{Version: in.AssignmentVersion, UserID: in.UserID, Remove: in.Remove})
	}))
}
