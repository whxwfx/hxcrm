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

func callSession(tx *gorm.DB, a spec.AccessScope, id uuid.UUID) (*entity.Communication, error) {
	v, err := commGet(tx, a, id)
	if err != nil {
		return nil, err
	}
	if v.Channel != "phone" || v.State != "received" && v.State != "sent" {
		return nil, conflict()
	}
	return v, nil
}
func (s *CallStore) Insert(ctx context.Context, a spec.AccessScope, v *entity.CallRecording) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		call, err := callSession(tx, a, v.CommunicationID)
		if err != nil {
			return err
		}
		if _, err := contactFor(tx, a, call); err != nil {
			return err
		}
		if err := changed(tx.Clauses(clause.OnConflict{DoNothing: true}).Create(v)); err != nil {
			return err
		}
		return pilotLog(tx, a, "recording", v.CommunicationID, 1, "record", v.State, "")
	}))
}
func recordingRows(db *gorm.DB, a spec.AccessScope, id uuid.UUID) *gorm.DB {
	return db.Model(&entity.CallRecording{}).Where("communication_id=? AND communication_id IN (?) AND expires_at>?", id, commRows(db, a).Select("id"), time.Now())
}
func (s *CallStore) Recording(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.CallRecording, error) {
	var v entity.CallRecording
	err := recordingRows(s.db.WithContext(ctx), a, id).Take(&v).Error
	return &v, directoryError(err)
}
func (s *CallStore) UpdateVersion(ctx context.Context, a spec.AccessScope, v *entity.CallRecording, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := recordingRows(tx, a, v.CommunicationID).Where("version=?", v.Version-1)
		if v.State == "erased" {
			if err := changed(q.Delete(&entity.CallRecording{})); err != nil {
				return err
			}
		} else if err := changed(q.Select("version", "state", "transcript").Updates(v)); err != nil {
			return err
		}
		return pilotLog(tx, a, "recording", v.CommunicationID, v.Version, v.State, v.State, note)
	}))
}
func (s *CallStore) InsertSummary(ctx context.Context, a spec.AccessScope, v *entity.CallSummary) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		call, err := callSession(tx, a, v.CommunicationID)
		if err != nil {
			return err
		}
		if v.TranscriptVersion > 0 {
			var rec entity.CallRecording
			if err := recordingRows(tx, a, v.CommunicationID).Select("version").Clauses(clause.Locking{Strength: "SHARE"}).Where("version=?", v.TranscriptVersion).Take(&rec).Error; err != nil {
				return err
			}
		}
		if v.PromisorID != nil && *v.PromisorID != call.PersonID && *v.PromisorID != call.OwnerID {
			return conflict()
		}
		if err := changed(tx.Clauses(clause.OnConflict{DoNothing: true}).Create(v)); err != nil {
			return err
		}
		return pilotLog(tx, a, "summary", v.ID, 1, "draft", v.State, "")
	}))
}
func (s *CallStore) Summary(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*entity.CallSummary, error) {
	db := s.db.WithContext(ctx)
	var v entity.CallSummary
	err := db.Where("id=? AND communication_id IN (?)", id, commRows(db, a).Select("id")).Take(&v).Error
	return &v, directoryError(err)
}
func (s *CallStore) UpdateSummary(ctx context.Context, g spec.PilotScope, v *entity.CallSummary, task *entity.SalesTask, note string) error {
	return directoryError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		call, err := callSession(tx, g.Access, v.CommunicationID)
		if err != nil {
			return err
		}
		if task != nil && v.TranscriptVersion > 0 {
			var rec entity.CallRecording
			if err := recordingRows(tx, g.Access, v.CommunicationID).Select("version").Clauses(clause.Locking{Strength: "SHARE"}).Where("version=?", v.TranscriptVersion).Take(&rec).Error; err != nil {
				return err
			}
		}
		if task != nil {
			task.BusinessID = call.BusinessID
			if err := NewSalesTaskStore(tx).Insert(ctx, *g.Follow, task); err != nil {
				return err
			}
			v.TaskID = &task.ID
		}
		if err := changed(tx.Model(v).Where("version=? AND state='draft'", v.Version-1).Select("version", "state", "task_id", "due_at", "reviewed_by").Updates(v)); err != nil {
			return err
		}
		return pilotLog(tx, g.Access, "summary", v.ID, v.Version, "review", v.State, note)
	}))
}
