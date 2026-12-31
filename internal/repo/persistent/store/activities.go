package store

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

// 一场活动一行。无关联时按活动归属，有关联时至少有一项可见才出现在时间线。
// 附件、正文、参与人、派生任务要求全部关联均可读。
func activities(db *gorm.DB, a spec.AccessScope, full bool) *gorm.DB {
	q := db.Model(&entity.Activity{}).Where("business_id IN (?)", salesBusinesses(db, a).Select("id"))
	standalone := db.Model(&entity.Activity{}).Select("id")
	for _, scope := range salesScopes(a) {
		standalone = scoped(standalone, scope)
	}
	anyLink := db.Model(&entity.ActivityLink{}).Select("activity_id")
	allowed := db.Model(&entity.ActivityLink{}).Select("activity_id").Where("responsibility_id IN (?)", salesAssignments(db, a).Select("id"))
	q = q.Where("((id NOT IN (?) AND id IN (?)) OR id IN (?))", anyLink, standalone, allowed)
	if full {
		hidden := db.Model(&entity.ActivityLink{}).Select("activity_id").Where("responsibility_id NOT IN (?)", salesAssignments(db, a).Select("id"))
		q = q.Where("id NOT IN (?)", hidden)
	}
	return q
}

// 按整页批量取关联、人员和附件元数据，不读取附件内容。
func activityViews(db *gorm.DB, a spec.AccessScope, rows []entity.Activity) ([]spec.ActivityView, error) {
	out := make([]spec.ActivityView, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]uuid.UUID, 0, len(rows))
	index := map[uuid.UUID]int{}
	for i, row := range rows {
		ids = append(ids, row.ID)
		index[row.ID] = i
		out[i] = spec.ActivityView{Activity: row, OpportunityIDs: []uuid.UUID{}}
	}
	var links []entity.ActivityLink
	if err := db.Where("activity_id IN ?", ids).Order("responsibility_id").Find(&links).Error; err != nil {
		return nil, err
	}
	if len(links) > 0 {
		var rs []entity.Responsibility
		refs := db.Model(&entity.ActivityLink{}).Select("responsibility_id").Where("activity_id IN ?", ids)
		if err := salesAssignments(db, a).Where("id IN (?)", refs).Find(&rs).Error; err != nil {
			return nil, err
		}
		allowed := map[uuid.UUID]entity.Responsibility{}
		for _, r := range rs {
			allowed[r.ID] = r
		}
		for _, link := range links {
			item := &out[index[link.ActivityID]]
			r, ok := allowed[link.ResponsibilityID]
			if !ok {
				item.Partial = true
				continue
			}
			if r.ResourceType == "customer" {
				item.CustomerID = &r.ResourceID
			} else {
				item.OpportunityIDs = append(item.OpportunityIDs, r.ResourceID)
			}
		}
	}
	var full, people []uuid.UUID
	for i := range out {
		v := &out[i]
		if v.Partial {
			if v.CustomerID == nil && len(v.OpportunityIDs) == 0 {
				return nil, gorm.ErrRecordNotFound
			}
			v.Activity.Summary = ""
			v.Activity.Objection = ""
			v.Activity.Participants = []uuid.UUID{}
			continue
		}
		full = append(full, v.Activity.ID)
		people = append(people, v.Activity.Participants...)
	}
	if len(people) > 0 {
		var visibleIDs []uuid.UUID
		if err := visible[entity.Person](db, *a.Directory).Where("id IN ?", people).Pluck("id", &visibleIDs).Error; err != nil {
			return nil, err
		}
		known := map[uuid.UUID]bool{}
		for _, id := range visibleIDs {
			known[id] = true
		}
		for i := range out {
			v := &out[i].Activity
			v.Participants = slices.DeleteFunc(v.Participants, func(id uuid.UUID) bool { return !known[id] })
		}
	}
	if len(full) > 0 {
		var files []entity.SalesAttachment
		if err := db.Omit("content").Where("activity_id IN ? AND expires_at>?", full, time.Now()).Order("created_at").Find(&files).Error; err != nil {
			return nil, err
		}
		for _, f := range files {
			i := index[f.ActivityID]
			out[i].Attachments = append(out[i].Attachments, f)
		}
	}
	return out, nil
}

func (s *ActivityStore) List(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.ListResult[spec.ActivityView], error) {
	db := s.db.WithContext(ctx)
	query := activities(db, a, false)
	if q.BusinessID != nil {
		query = query.Where("business_id=?", *q.BusinessID)
	}
	if q.Kind != "" {
		query = query.Where("kind=?", q.Kind)
	}
	if q.From != nil {
		query = query.Where("occurred_at>=?", q.From)
	}
	if q.Until != nil {
		query = query.Where("occurred_at<?", q.Until)
	}
	for kind, id := range map[string]*uuid.UUID{"opportunity": q.OpportunityID, "customer": q.CustomerID} {
		if id != nil {
			targets := salesAssignments(db, a).Select("id").Where("resource_type=? AND resource_id=?", kind, *id)
			query = query.Where("id IN (?)", db.Model(&entity.ActivityLink{}).Select("activity_id").Where("responsibility_id IN (?)", targets))
		}
	}
	if q.LineID != nil {
		targets := assignedSales[entity.Opportunity](db, a).Select("responsibility_id").Where("line_id=?", *q.LineID)
		query = query.Where("id IN (?)", db.Model(&entity.ActivityLink{}).Select("activity_id").Where("responsibility_id IN (?)", targets))
	}
	rows, err := page[entity.Activity](query, q.PageQuery, "occurred_at DESC,id")
	if err != nil {
		return nil, err
	}
	items, err := activityViews(db, a, rows.Items)
	return &spec.ListResult[spec.ActivityView]{Items: items, Total: rows.Total}, directoryError(err)
}
func (s *ActivityStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.ActivityView, error) {
	db := s.db.WithContext(ctx)
	var row entity.Activity
	if err := activities(db, a, false).Where("id=?", id).Take(&row).Error; err != nil {
		return nil, directoryError(err)
	}
	items, err := activityViews(db, a, []entity.Activity{row})
	if err != nil {
		return nil, directoryError(err)
	}
	return &items[0], nil
}
func (s *ActivityStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.Activity, opps []uuid.UUID, customer *uuid.UUID) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		org, err := salesBusiness(tx, a, v.BusinessID)
		if err != nil {
			return err
		}
		v.OrgID = org
		if len(v.Participants) > 0 {
			var count int64
			if err := visible[entity.Person](tx, *a.Directory).Where("org_id=? AND id IN ?", org, v.Participants).Count(&count).Error; err != nil {
				return err
			}
			if count != int64(len(v.Participants)) {
				return gorm.ErrRecordNotFound
			}
		}
		var ids []uuid.UUID
		if len(opps) > 0 {
			if err := assignedSales[entity.Opportunity](tx, a).Where("business_id=? AND id IN ?", v.BusinessID, opps).Pluck("responsibility_id", &ids).Error; err != nil {
				return err
			}
			if len(ids) != len(opps) {
				return gorm.ErrRecordNotFound
			}
		}
		if customer != nil {
			var c entity.Customer
			if err := assignedSales[entity.Customer](tx, a).Where("business_id=? AND id=?", v.BusinessID, *customer).Take(&c).Error; err != nil {
				return err
			}
			ids = append(ids, c.ResponsibilityID)
		}
		if err := tx.Create(v).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		var locked []entity.Responsibility
		if err := salesAssignments(tx, a).Where("id IN ? AND status='assigned'", ids).Order("id").Clauses(clause.Locking{Strength: "UPDATE"}).Find(&locked).Error; err != nil {
			return err
		}
		if len(locked) != len(ids) {
			return conflict()
		}
		links := make([]entity.ActivityLink, len(ids))
		for i, id := range ids {
			links[i] = entity.ActivityLink{ActivityID: v.ID, ResponsibilityID: id}
		}
		return tx.Create(&links).Error
	}))
}

func (s *AttachmentStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.SalesAttachment) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activity entity.Activity
		if err := activities(tx, a, true).Where("id=?", v.ActivityID).Take(&activity).Error; err != nil {
			return err
		}
		return tx.Create(v).Error
	}))
}
func (s *AttachmentStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (entity.SalesAttachment, error) {
	db := s.db.WithContext(ctx)
	var row entity.SalesAttachment
	err := db.Where("id=? AND expires_at>? AND activity_id IN (?)", id, time.Now(), activities(db, a, true).Select("id")).Take(&row).Error
	return row, directoryError(err)
}
func (s *AttachmentStore) DeleteExpired(ctx context.Context, now time.Time) error {
	return directoryError(s.db.WithContext(ctx).Where("expires_at<=?", now).Delete(&entity.SalesAttachment{}).Error)
}
