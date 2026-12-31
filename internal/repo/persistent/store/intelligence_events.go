package store

import (
	"context"
	"database/sql"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *IntelEventStore) List(ctx context.Context, a spec.AccessScope, q spec.IntelQuery) (*spec.ListResult[entity.IntelEvent], error) {
	db := s.db.WithContext(ctx)
	events := intelRows[entity.IntelEvent](db, a)
	if q.LineID != nil || q.Region != "" || q.Search != "" {
		articles := db.Model(&entity.IntelArticle{}).Select("event_id")
		if q.LineID != nil {
			articles = articles.Where("line_id=?", q.LineID)
		}
		if q.Region != "" {
			articles = articles.Where("region=?", q.Region)
		}
		if q.Search != "" {
			articles = articles.Where("(strpos(lower(title),lower(?))>0 OR event_id IN (?))", q.Search,
				intelRows[entity.IntelEvent](db, a).Select("id").Where("strpos(lower(document_no),lower(?))>0 OR strpos(lower(issuer),lower(?))>0", q.Search, q.Search))
		}
		events = events.Where("id IN (?)", articles)
	}
	return page[entity.IntelEvent](events, q.PageQuery, "created_at DESC,id")
}

func (s *IntelEventStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.IntelEventView, error) {
	var v spec.IntelEventView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := intelRows[entity.IntelEvent](tx, a).Where("id=?", id).Take(&v.Event).Error; err != nil {
			return err
		}
		if err := tx.Where("event_id=?", id).Order("kind,revision").Find(&v.Editions).Error; err != nil {
			return err
		}
		editions := tx.Model(&entity.IntelEdition{}).Select("id").Where("event_id=?", id)
		return tx.Where("edition_id IN (?)", editions).Order("created_at,edition_id,version").Find(&v.Decisions).Error
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return &v, directoryError(err)
}

func (s *IntelEventStore) Articles(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.ListResult[entity.IntelArticle], error) {
	db := s.db.WithContext(ctx)
	query := db.Model(&entity.IntelArticle{}).Where("event_id IN (?)", intelRows[entity.IntelEvent](db, a).Select("id").Where("id=?", id))
	return page[entity.IntelArticle](query, q, "created_at DESC,id")
}

func sameIntelContent(x, y *entity.IntelArticle) bool {
	return x.Kind == y.Kind && x.Revision == y.Revision && x.Title == y.Title && x.Body == y.Body && x.Region == y.Region &&
		x.LineID == y.LineID && slices.Equal(x.Keywords, y.Keywords) && x.PublishedAt.Equal(y.PublishedAt) &&
		(x.EffectiveAt == nil && y.EffectiveAt == nil || x.EffectiveAt != nil && y.EffectiveAt != nil && x.EffectiveAt.Equal(*y.EffectiveAt))
}

// 先定位并锁定归并事件。不同来源同时录入时只有一个事务能为该版写入原文。
func (s *IntelEventStore) InsertArticle(ctx context.Context, a spec.AccessScope, host string, event *entity.IntelEvent, v *entity.IntelArticle) (*spec.IntelReceiptView, error) {
	var result spec.IntelReceiptView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		src, err := usableIntelSource(tx, a, v.SourceID)
		if err != nil {
			return err
		}
		if src.Host != host || v.Original && src.Kind != "official" {
			return conflict()
		}
		if err := checkLine(tx, src.OrgID, v.LineID); err != nil {
			return err
		}
		event.OrgID = src.OrgID
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(event).Error; err != nil {
			return err
		}
		var e entity.IntelEvent
		if err := intelRows[entity.IntelEvent](tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("org_id=? AND issuer=? AND document_no=?", event.OrgID, event.Issuer, event.DocumentNo).Take(&e).Error; err != nil {
			return err
		}
		v.EventID = e.ID
		inserted := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(v)
		if inserted.Error != nil {
			return inserted.Error
		}
		if inserted.RowsAffected == 0 {
			var old entity.IntelArticle
			if err := tx.Where("source_id=? AND external_id=?", v.SourceID, v.ExternalID).Take(&old).Error; err != nil {
				return err
			}
			if old.EventID != e.ID || old.Original != v.Original || old.Link != v.Link || !sameIntelContent(&old, v) {
				return conflict()
			}
			v.ID = old.ID
		}
		result.EventID, result.ArticleID = e.ID, v.ID
		if !v.Original {
			return nil
		}
		var edition entity.IntelEdition
		found := tx.Where("event_id=? AND kind=? AND revision=?", e.ID, v.Kind, v.Revision).Limit(1).Find(&edition)
		if found.Error != nil {
			return found.Error
		}
		if found.RowsAffected == 0 {
			edition = entity.IntelEdition{ID: uuid.New(), EventID: e.ID, ArticleID: v.ID, Kind: v.Kind, Revision: v.Revision,
				Title: v.Title, Region: v.Region, LineID: v.LineID, Keywords: v.Keywords, PublishedAt: v.PublishedAt, EffectiveAt: v.EffectiveAt,
				State: "pending", Version: 1}
			if err := tx.Create(&edition).Error; err != nil {
				return err
			}
		} else if edition.ArticleID != v.ID {
			var original entity.IntelArticle
			if err := tx.Where("id=?", edition.ArticleID).Take(&original).Error; err != nil {
				return err
			}
			if !sameIntelContent(&original, v) {
				return conflict()
			}
		}
		result.EditionID = &edition.ID
		return nil
	})
	return &result, directoryError(err)
}
