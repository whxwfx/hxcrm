package store

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func scopedEditions(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return db.Model(&entity.IntelEdition{}).Where("event_id IN (?)", intelRows[entity.IntelEvent](db, a).Select("id"))
}

// 候选预览与提交复核共用查询。先按目录、商机授权过滤，再匹配地址和暂停原因。
// 关键词按字面量匹配，避免把用户输入的 %、_ 当作通配符。
func intelMatches(db *gorm.DB, a spec.AccessScope, edition uuid.UUID) *gorm.DB {
	return db.Table("crm_opportunities AS o").
		Joins("JOIN crm_businesses AS b ON b.id=o.business_id").
		Joins("JOIN crm_responsibilities AS r ON r.id=o.responsibility_id").
		Joins("JOIN crm_intel_editions AS d ON d.id=? AND d.line_id=o.line_id", edition).
		Joins("JOIN crm_intel_events AS e ON e.id=d.event_id AND e.org_id=b.org_id").
		Where("d.id IN (?)", scopedEditions(db, a).Select("id")).
		Where("b.id IN (?) AND b.status='active'", salesBusinesses(db, *a.Sales).Select("id")).
		Where("r.id IN (?) AND r.status='assigned' AND r.org_id=b.org_id", salesAssignments(db, *a.Sales).Select("id")).
		Where("o.state='paused' AND strpos(b.address,d.region)>0").
		Where("EXISTS (SELECT 1 FROM jsonb_array_elements_text(d.keywords) AS kw(word) WHERE strpos(lower(o.reason),kw.word)>0)").
		Select(`d.id AS edition_id,o.id AS opportunity_id,b.id AS business_id,r.owner_id,
 o.version AS opportunity_version,r.version AS assignment_version,b.version AS business_version,
 b.name,d.region,o.reason,o.review_at,
 (SELECT kw.word FROM jsonb_array_elements_text(d.keywords) AS kw(word)
 WHERE strpos(lower(o.reason),kw.word)>0 ORDER BY length(kw.word) DESC,kw.word LIMIT 1) AS keyword`)
}

func (s *IntelImpactStore) Candidates(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.ListResult[entity.IntelImpact], error) {
	db := s.db.WithContext(ctx)
	if a.Sales == nil {
		return nil, directoryError(gorm.ErrRecordNotFound)
	}
	return page[entity.IntelImpact](intelMatches(db, a, id).Where("d.state='pending'"), q, "o.id")
}

func (s *IntelImpactStore) List(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.ListResult[entity.IntelImpact], error) {
	db := s.db.WithContext(ctx)
	if a.Sales == nil {
		return nil, directoryError(gorm.ErrRecordNotFound)
	}
	query := db.Model(&entity.IntelImpact{}).Where("edition_id=? AND edition_id IN (?)", id, scopedEditions(db, a).Select("id")).
		Where("opportunity_id IN (?)", assignedSales[entity.Opportunity](db, *a.Sales).Select("id"))
	return page[entity.IntelImpact](query, q, "opportunity_id")
}

func loadIntelTargets(tx *gorm.DB, a spec.AccessScope, org uuid.UUID, in spec.IntelDecisionInput, v *spec.IntelReviewView) error {
	ed := v.Edition
	if err := tx.Where("id=?", ed.ArticleID).Take(&v.Article).Error; err != nil {
		return err
	}
	if _, err := usableIntelSource(tx, a, v.Article.SourceID); err != nil {
		return err
	}
	var newer int64
	if err := tx.Model(&entity.IntelEdition{}).Where("event_id=? AND kind=? AND revision>? AND state IN ('published','withdrawn')", ed.EventID, ed.Kind, ed.Revision).Count(&newer).Error; err != nil {
		return err
	}
	if newer > 0 {
		return conflict()
	}
	if len(in.Targets) > 0 {
		ids := make([]uuid.UUID, 0, len(in.Targets))
		for _, item := range in.Targets {
			ids = append(ids, item.OpportunityID)
		}
		// 冻结选中商机及其当前主责与主体版本，交接或恢复推进都会使旧预览失效。
		if err := intelMatches(tx, a, ed.ID).Where("o.id IN ?", ids).Order("o.id").
			Clauses(clause.Locking{Strength: "SHARE"}).Find(&v.Impacts).Error; err != nil {
			return err
		}
	}
	return tx.Clauses(clause.Locking{Strength: "SHARE"}).
		Where("org_id=? AND line_id=? AND region=? AND cancelled_at IS NULL", org, ed.LineID, ed.Region).
		Where("(source_id IS NULL OR source_id=?)", v.Article.SourceID).Find(&v.Subscriptions).Error
}

func (s *IntelImpactStore) UpdateEdition(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.IntelDecisionInput, decide func(*spec.IntelReviewView) (*spec.IntelDecisionView, error)) error {
	if a.Sales == nil {
		return directoryError(gorm.ErrRecordNotFound)
	}
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var event entity.IntelEvent
		// 同一事件不同修订也要串行，防止旧版晚到覆盖已经发布的新版。
		ref := tx.Model(&entity.IntelEdition{}).Select("event_id").Where("id=?", id)
		if err := intelRows[entity.IntelEvent](tx, a).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN (?)", ref).Take(&event).Error; err != nil {
			return err
		}
		var v spec.IntelReviewView
		if err := tx.Where("id=? AND event_id=?", id, event.ID).Take(&v.Edition).Error; err != nil {
			return err
		}
		if v.Edition.Version != in.Version {
			return conflict()
		}
		if in.Action == "publish" {
			if err := loadIntelTargets(tx, a, event.OrgID, in, &v); err != nil {
				return err
			}
		}
		out, err := decide(&v)
		if err != nil {
			return err
		}
		if err := changed(tx.Model(&entity.IntelEdition{}).Where("id=? AND version=?", id, in.Version).
			Updates(map[string]any{"version": out.Decision.Version, "state": out.State})); err != nil {
			return err
		}
		if err := tx.Create(&out.Decision).Error; err != nil {
			return err
		}
		if len(out.Impacts) > 0 {
			if err := tx.CreateInBatches(&out.Impacts, 200).Error; err != nil {
				return err
			}
		}
		if out.State == "withdrawn" {
			out.Recipients, err = withdrawalRecipients(tx, id)
			if err != nil {
				return err
			}
		}
		if len(out.Recipients) == 0 {
			return nil
		}
		notices := make([]entity.IntelNotice, 0, len(out.Recipients))
		for _, user := range out.Recipients {
			notices = append(notices, entity.IntelNotice{ID: uuid.New(), UserID: user, EventID: event.ID, EditionID: id, Action: in.Action})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&notices, 500).Error
	}))
}

// 撤回同时覆盖原接收人和已交接商机的当前负责人。取消订阅不丢弃更正通知。
func withdrawalRecipients(tx *gorm.DB, id uuid.UUID) ([]uuid.UUID, error) {
	var prior, current []uuid.UUID
	if err := tx.Model(&entity.IntelNotice{}).Where("edition_id=? AND action='publish'", id).Pluck("user_id", &prior).Error; err != nil {
		return nil, err
	}
	impacts := tx.Model(&entity.IntelImpact{}).Where("edition_id=?", id).Select("opportunity_id")
	if err := tx.Model(&entity.Responsibility{}).Clauses(clause.Locking{Strength: "SHARE"}).
		Where("resource_type='opportunity' AND status='assigned' AND resource_id IN (?)", impacts).Order("id").Pluck("owner_id", &current).Error; err != nil {
		return nil, err
	}
	return append(prior, current...), nil
}
