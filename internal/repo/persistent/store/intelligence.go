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

func intelRows[T any](db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return orgRows(db.Model(new(T)), &a, a.Read)
}

func usableIntelSource(tx *gorm.DB, a spec.AccessScope, id uuid.UUID) (*entity.IntelSource, error) {
	var v entity.IntelSource
	err := intelRows[entity.IntelSource](tx, a).Clauses(clause.Locking{Strength: "SHARE"}).Where("id=?", id).Take(&v).Error
	if err != nil {
		return nil, err
	}
	if v.DisabledAt != nil || v.ExpiresAt != nil && !v.ExpiresAt.After(time.Now()) {
		return nil, conflict()
	}
	return &v, nil
}

func (s *IntelSourceStore) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.IntelSource], error) {
	return page[entity.IntelSource](intelRows[entity.IntelSource](s.db.WithContext(ctx), a), q, "created_at DESC,id")
}

func (s *IntelSourceStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.IntelSource) error {
	return directoryError(s.db.WithContext(ctx).Create(v).Error)
}

func (s *IntelSourceStore) Disable(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := changed(intelRows[entity.IntelSource](tx, a).Where("id=? AND disabled_at IS NULL", id).
			Updates(map[string]any{"disabled_at": time.Now(), "disabled_by": a.ActorID})); err != nil {
			return err
		}
		return salesChange(tx, a, "intel_source", id, 1, "disable", "disabled", "", "", id)
	}))
}

func (s *IntelSubscriptionStore) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.IntelSubscription], error) {
	rows := intelRows[entity.IntelSubscription](s.db.WithContext(ctx), a).Where("user_id=?", a.ActorID)
	return page[entity.IntelSubscription](rows, q, "created_at DESC,id")
}

func (s *IntelSubscriptionStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.IntelSubscription) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := checkLine(tx, v.OrgID, v.LineID); err != nil {
			return err
		}
		if v.SourceID != nil {
			source, err := usableIntelSource(tx, a, *v.SourceID)
			if err != nil {
				return err
			}
			if source.Kind != "official" {
				return conflict()
			}
			if source.OrgID != v.OrgID {
				return gorm.ErrRecordNotFound
			}
		}
		return tx.Create(v).Error
	}))
}

func (s *IntelSubscriptionStore) Cancel(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := changed(intelRows[entity.IntelSubscription](tx, a).Where("id=? AND user_id=? AND cancelled_at IS NULL", id, a.ActorID).
			Update("cancelled_at", time.Now())); err != nil {
			return err
		}
		return salesChange(tx, a, "intel_subscription", id, 1, "cancel", "cancelled", "", "", id)
	}))
}

// 通知只引用情报版本。商机与主体明细通过独立影响查询按当前数据范围读取。
func intelNotices(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return db.Model(&entity.IntelNotice{}).Where("user_id=? AND event_id IN (?)", a.ActorID, intelRows[entity.IntelEvent](db, a).Select("id"))
}

func (s *IntelNoticeStore) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.IntelNotice], error) {
	return page[entity.IntelNotice](intelNotices(s.db.WithContext(ctx), a), q, "created_at DESC,id")
}

func (s *IntelNoticeStore) SetRead(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return changed(intelNotices(s.db.WithContext(ctx), a).Where("id=?", id).Update("read_at", gorm.Expr("COALESCE(read_at,?)", time.Now())))
}
