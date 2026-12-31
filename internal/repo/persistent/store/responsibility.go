package store

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

type ResponsibilityReadStore struct{ db *gorm.DB }

func NewResponsibilityReader(db *gorm.DB) *ResponsibilityReadStore {
	return &ResponsibilityReadStore{db}
}

// 任何筛选和计数都要在授权范围内。空集合不匹配任何行。
func scoped(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	switch {
	case a.All:
		return db
	case a.Self:
		return db.Where("(owner_id = ? OR org_id IN ?)", a.ActorID, a.OrgIDs)
	default:
		return db.Where("org_id IN ?", a.OrgIDs)
	}
}

func page[T any](db *gorm.DB, q spec.PageQuery, order string) (*spec.ListResult[T], error) {
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, ecode.Adopt("count", err)
	}
	var rows []T
	if err := db.Order(order).Offset(q.GetOffset()).Limit(q.GetLimit()).Find(&rows).Error; err != nil {
		return nil, ecode.Adopt("find", err)
	}
	result := spec.NewListResult(rows, total)
	return &result, nil
}

func (s *ResponsibilityReadStore) List(ctx context.Context, a spec.AccessScope, q spec.ResponsibilityQuery) (*spec.ListResult[entity.Responsibility], error) {
	db := scoped(s.db.WithContext(ctx).Model(&entity.Responsibility{}), a)
	if q.OwnerID != nil {
		db = db.Where("owner_id = ?", *q.OwnerID)
	}
	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}
	return page[entity.Responsibility](db, q.PageQuery, "id")
}

func (s *ResponsibilityReadStore) ListChanges(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.ListResult[entity.ResponsibilityChange], error) {
	// 同时约束当前归属和历史快照，旧部门不能凭记录 ID 继续访问。
	db := s.db.WithContext(ctx)
	current := scoped(db.Model(&entity.Responsibility{}), a).Select("id").Where("id = ?", id)
	changes := scoped(db.Model(&entity.ResponsibilityChange{}), a).Where("responsibility_id IN (?)", current)
	return page[entity.ResponsibilityChange](changes, q, "version DESC")
}

type ResponsibilityWriteStore struct{ db *gorm.DB }

func NewResponsibilityWriter(db *gorm.DB) *ResponsibilityWriteStore {
	return &ResponsibilityWriteStore{db}
}

func appendChanges(tx *gorm.DB, a spec.AccessScope, rows []entity.Responsibility, action string) error {
	changes := make([]entity.ResponsibilityChange, len(rows))
	for i, r := range rows {
		changes[i] = entity.ResponsibilityChange{ResponsibilityID: r.ID, Version: r.Version, Action: action,
			OrgID: r.OrgID, OwnerID: r.OwnerID, ActorID: a.ActorID, RequestID: a.RequestID}
	}
	return tx.CreateInBatches(changes, 500).Error
}

func (s *ResponsibilityWriteStore) Insert(ctx context.Context, a spec.AccessScope, r *entity.Responsibility) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(r).Error; err != nil {
			return err
		}
		return appendChanges(tx, a, []entity.Responsibility{*r}, "register")
	})
	return ecode.Adopt("Insert", err)
}

// 使用 PostgreSQL UPDATE RETURNING 记录实际变更的版本，避免先读后写的竞争。
func (s *ResponsibilityWriteStore) update(ctx context.Context, a spec.AccessScope, action string, change func(*gorm.DB) *gorm.DB) (int64, error) {
	var rows []entity.Responsibility
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		db := scoped(tx.Model(&rows).Clauses(clause.Returning{}), a)
		if err := change(db).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		// 交接或释放时清除旧协作授权。新负责人按需重新授权。
		if action == "transfer" || action == "release" {
			ids := make([]uuid.UUID, 0, len(rows))
			for _, r := range rows {
				ids = append(ids, r.ID)
			}
			if err := tx.Where("responsibility_id IN ?", ids).Delete(&entity.SalesMember{}).Error; err != nil {
				return err
			}
		}
		return appendChanges(tx, a, rows, action)
	})
	if err != nil {
		return 0, ecode.Adopt("update", err)
	}
	return int64(len(rows)), nil
}

func (s *ResponsibilityWriteStore) ClearOwner(ctx context.Context, a spec.AccessScope, owner uuid.UUID) (int64, error) {
	var released int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := releaseWork(tx, a, owner); err != nil {
			return err
		}
		// 停用用户可能只有协作权。即使没有主责，也在主管授权范围内撤销这些授权。
		allowed := scoped(tx.Model(&entity.Responsibility{}), a).Select("id")
		var removed []entity.SalesMember
		if err := tx.Clauses(clause.Returning{}).Where("user_id=? AND responsibility_id IN (?)", owner, allowed).Delete(&removed).Error; err != nil {
			return err
		}
		for _, member := range removed {
			if err := salesChange(tx, a, "membership", uuid.New(), 1, "release", "", "", "", member); err != nil {
				return err
			}
		}
		var err error
		released, err = NewResponsibilityWriter(tx).update(ctx, a, "release", func(db *gorm.DB) *gorm.DB {
			return db.Where("owner_id = ?", owner).Updates(map[string]any{
				"owner_id": nil, "status": entity.Unassigned, "version": gorm.Expr("version + 1"),
			})
		})
		return err
	})
	if err != nil {
		return 0, ecode.Adopt("ClearOwner", err)
	}
	return released, nil
}

func (s *ResponsibilityWriteStore) SetOwnerByVersion(ctx context.Context, a spec.AccessScope, in spec.TransferInput) error {
	n, err := s.update(ctx, a, "transfer", func(db *gorm.DB) *gorm.DB {
		return db.Where("id = ? AND version = ?", in.ID, in.Version).
			Where("(owner_id IS NULL OR owner_id <> ? OR org_id <> ?)", in.OwnerID, in.OrgID).
			Updates(map[string]any{"org_id": in.OrgID, "owner_id": in.OwnerID, "status": entity.PendingReceipt, "version": in.Version + 1})
	})
	if err == nil && n == 0 {
		return ecode.E("SetOwnerByVersion", ecode.ErrCodeConflict, "", nil)
	}
	return err
}

func (s *ResponsibilityWriteStore) SetAssignedByVersion(ctx context.Context, a spec.AccessScope, id uuid.UUID, version int64) error {
	n, err := s.update(ctx, a, "accept", func(db *gorm.DB) *gorm.DB {
		return db.Where("id = ? AND version = ? AND owner_id = ? AND status = ?", id, version, a.ActorID, entity.PendingReceipt).
			Updates(map[string]any{"status": entity.Assigned, "version": version + 1})
	})
	if err == nil && n == 0 {
		return ecode.E("SetAssignedByVersion", ecode.ErrCodeConflict, "", nil)
	}
	return err
}
