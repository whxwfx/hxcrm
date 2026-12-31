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

func notices(db *gorm.DB, a spec.AccessScope) *gorm.DB {
	return db.Model(&entity.SalesNotice{}).Where("user_id=? AND task_id IN (?)", a.ActorID, tasksFor(db, a, true).Select("id"))
}
func (s *NoticeStore) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.ListResult[entity.SalesNotice], error) {
	return page[entity.SalesNotice](notices(s.db.WithContext(ctx), a), q, "created_at DESC,id")
}
func (s *NoticeStore) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (entity.SalesNotice, error) {
	var n entity.SalesNotice
	err := notices(s.db.WithContext(ctx), a).Where("id=?", id).Take(&n).Error
	return n, directoryError(err)
}
func (s *NoticeStore) SetRead(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return directoryError(changed(notices(s.db.WithContext(ctx), a).Where("id=?", id).Update("read_at", gorm.Expr("COALESCE(read_at,?)", time.Now()))))
}
func (s *WorkbenchStore) Counts(ctx context.Context, a spec.AccessScope, start, end, now time.Time) (spec.WorkbenchView, error) {
	db := s.db.WithContext(ctx)
	var v spec.WorkbenchView
	err := tasksFor(db, a, true).Where("state IN ('open','doing')").
		Select("count(*) AS open,count(*) FILTER(WHERE due_at<?) AS overdue,count(*) FILTER(WHERE due_at>=? AND due_at<?) AS today", now, start, end).
		Row().Scan(&v.Open, &v.Overdue, &v.Today)
	if err != nil {
		return v, directoryError(err)
	}
	err = notices(db, a).Where("read_at IS NULL").Count(&v.Unread).Error
	return v, directoryError(err)
}

func (s *WorkbenchStore) GetSetting(ctx context.Context, id uuid.UUID) (entity.ReminderSetting, error) {
	var pref entity.ReminderSetting
	r := s.db.WithContext(ctx).Where("user_id=?", id).Limit(1).Find(&pref)
	if r.RowsAffected == 0 {
		pref = entity.ReminderSetting{UserID: id, Frequency: "once", OffsetMinutes: 480}
	}
	return pref, directoryError(r.Error)
}
func (s *WorkbenchStore) SaveSetting(ctx context.Context, p *entity.ReminderSetting) error {
	return directoryError(s.db.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(p).Error)
}
func (s *ReminderStore) Owners(ctx context.Context, now time.Time) ([]uuid.UUID, error) {
	db := s.db.WithContext(ctx)
	tasks := db.Model(&entity.SalesTask{}).Select("responsibility_id").Where("state IN ('open','doing') AND remind_at<=?", now)
	var ids []uuid.UUID
	err := db.Model(&entity.Responsibility{}).Distinct("owner_id").Where("status='assigned' AND id IN (?)", tasks).Pluck("owner_id", &ids).Error
	return ids, directoryError(err)
}

func (s *ReminderStore) InsertDue(ctx context.Context, a spec.AccessScope, now time.Time, cycle string, settingAt time.Time) (int64, error) {
	var added int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current entity.ReminderSetting
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("user_id=?", a.ActorID).Limit(1).Find(&current).Error; err != nil {
			return err
		}
		if !current.UpdatedAt.Equal(settingAt) {
			return nil
		}
		// 按主责顺序锁定，避免领取、释放、交接和提醒写入相互穿插。
		due := tx.Model(&entity.SalesTask{}).Select("responsibility_id").Where("state IN ('open','doing') AND remind_at<=?", now)
		var locked []uuid.UUID
		if err := tx.Model(&entity.Responsibility{}).Clauses(clause.Locking{Strength: "SHARE"}).Where("owner_id=? AND status='assigned' AND id IN (?)", a.ActorID, due).Order("id").Pluck("id", &locked).Error; err != nil {
			return err
		}
		if len(locked) == 0 {
			return nil
		}
		var taskIDs []uuid.UUID
		query := tasksFor(tx, a, true).Where("responsibility_id IN ? AND state IN ('open','doing') AND remind_at<=?", locked, now).
			Where("(contact_id IS NULL OR contact_id IN (?))", allowedContact(tx, a, now))
		if err := query.Pluck("id", &taskIDs).Error; err != nil {
			return err
		}
		rows := make([]entity.SalesNotice, 0, len(taskIDs))
		for _, id := range taskIDs {
			rows = append(rows, entity.SalesNotice{ID: uuid.New(), TaskID: id, UserID: a.ActorID, Cycle: cycle, CreatedAt: now})
		}
		if len(rows) == 0 {
			return nil
		}
		r := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, 500)
		added = r.RowsAffected
		return r.Error
	})
	return added, directoryError(err)
}
