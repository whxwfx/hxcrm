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

func sources(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return orgRows(db.Model(&entity.MetricSource{}), &a, a.Read, a.Directory)
}

func lockSource(tx *gorm.DB, a spec.AccessScope, id uuid.UUID) (*entity.MetricSource, error) {
	var src entity.MetricSource
	err := sources(tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).Take(&src).Error
	if err == nil && !src.ExpiresAt.After(time.Now()) {
		return nil, conflict()
	}
	return &src, err
}

func (s *MetricSourceStore) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.ListResult[entity.MetricSource], error) {
	db := sources(s.db.WithContext(ctx), a)
	if q.LineID != nil {
		db = db.Where("line_id=?", q.LineID)
	}
	return page[entity.MetricSource](db, q.PageQuery, "created_at DESC,id")
}

func (s *MetricSourceStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.MetricSource) error {
	db := s.db.WithContext(ctx)
	if err := checkLine(db, v.OrgID, v.LineID); err != nil {
		return directoryError(err)
	}
	return directoryError(db.Create(v).Error)
}

func (s *MetricSourceStore) InsertBinding(ctx context.Context, a spec.AccessScope, v *entity.MetricBinding) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		src, err := lockSource(tx, a, v.SourceID)
		if err != nil {
			return err
		}
		org, err := salesBusiness(tx, a, v.BusinessID)
		if err != nil {
			return err
		}
		if org != src.OrgID {
			return gorm.ErrRecordNotFound
		}
		return tx.Create(v).Error
	}))
}

func (s *MetricSourceStore) Bindings(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.CommerceQuery) (*spec.ListResult[entity.MetricBinding], error) {
	db := s.db.WithContext(ctx)
	query := db.Model(&entity.MetricBinding{}).Where("source_id=? AND source_id IN (?)", id, sources(db, a).Select("id"))
	if q.BusinessID != nil {
		query = query.Where("business_id=?", q.BusinessID)
	}
	return page[entity.MetricBinding](query, q.PageQuery, "external_id")
}

func (s *MetricEventStore) List(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.CommerceQuery) (*spec.ListResult[entity.MetricEvent], error) {
	db := s.db.WithContext(ctx)
	query := db.Model(&entity.MetricEvent{}).Where("source_id=? AND source_id IN (?)", id, sources(db, a).Select("id"))
	if q.ExternalID != "" {
		query = query.Where("external_id=?", q.ExternalID)
	}
	if q.Period != "" {
		query = query.Where("period=?", q.Period)
	}
	if q.State != "" {
		query = query.Where("state=?", q.State)
	}
	return page[entity.MetricEvent](query, q.PageQuery, "period DESC,external_id,revision DESC,created_at DESC,id")
}

// 同一来源串行接入、绑定和对账。重放只返回原事件，不篡改首次接收信息。
func (s *MetricEventStore) InsertEvent(ctx context.Context, a spec.AccessScope, v *entity.MetricEvent) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockSource(tx, a, v.SourceID); err != nil {
			return err
		}
		var existing entity.MetricEvent
		r := tx.Where("source_id=? AND event_id=?", v.SourceID, v.EventID).Limit(1).Find(&existing)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected > 0 {
			if existing.ExternalID != v.ExternalID ||
				existing.Period != v.Period ||
				existing.Value != v.Value ||
				existing.Revision != v.Revision ||
				existing.Complete != v.Complete ||
				!existing.OccurredAt.Equal(v.OccurredAt) {
				return conflict()
			}
			*v = existing
			return nil
		}
		var count int64
		if err := tx.Model(&entity.MetricEvent{}).Where("source_id=? AND external_id=? AND period=? AND revision=?", v.SourceID, v.ExternalID, v.Period, v.Revision).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			v.State = "conflict"
		} else {
			var b entity.MetricBinding
			r = tx.Where("source_id=? AND external_id=?", v.SourceID, v.ExternalID).Limit(1).Find(&b)
			if r.Error != nil {
				return r.Error
			}
			v.State = "unmatched"
			if r.RowsAffected > 0 {
				v.State = "accepted"
				v.BindingID = &b.ID
			}
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		return changed(tx.Model(&entity.MetricSource{}).Where("id=?", v.SourceID).Update("last_sync_at", v.CreatedAt))
	}))
}

func (s *MetricEventStore) ResolveBindings(ctx context.Context, a spec.AccessScope, id uuid.UUID, period string, summarize func([]entity.MetricEvent) (*spec.ReconcileView, error)) (*spec.ReconcileView, error) {
	var out *spec.ReconcileView
	var events []entity.MetricEvent
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockSource(tx, a, id); err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE crm_metric_events AS e SET state='accepted', binding_id=b.id, resolved_by=?, resolved_at=?
 FROM crm_metric_bindings b WHERE e.source_id=? AND e.period=? AND e.state='unmatched'
 AND b.source_id=e.source_id AND b.external_id=e.external_id`, a.ActorID, time.Now(), id, period).Error; err != nil {
			return err
		}
		if err := tx.Where("source_id=? AND period=?", id, period).Find(&events).Error; err != nil {
			return err
		}
		var err error
		out, err = summarize(events)
		if err != nil {
			return err
		}
		return salesChange(tx, a, "metric_reconciliation", uuid.New(), 1, "reconcile", "", period, id.String(), out)
	})
	return out, directoryError(err)
}
