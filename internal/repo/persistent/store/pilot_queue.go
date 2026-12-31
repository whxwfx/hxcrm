package store

import (
	"context"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *PilotQueue) Due(ctx context.Context, now time.Time) ([]spec.PilotWork, error) {
	db := s.db.WithContext(ctx)
	var rules, msgs []spec.PilotWork
	if err := db.Model(&entity.AutomationRule{}).Where("state='active' AND starts_at<=? AND ends_at>?", now, now).
		Select("id,executor_id AS actor_id,'rule' AS kind").Order("id").Scan(&rules).Error; err != nil {
		return nil, directoryError(err)
	}
	if err := db.Model(&entity.Communication{}).Where("state='queued' AND due_at<=?", now).
		Select("id,version,owner_id AS actor_id,'session' AS kind").Order("due_at,id").Scan(&msgs).Error; err != nil {
		return nil, directoryError(err)
	}
	return append(rules, msgs...), nil
}
func (s *PilotQueue) Purge(ctx context.Context, now time.Time) error {
	return directoryError(s.db.WithContext(ctx).Where("expires_at<=?", now).Delete(&entity.CallRecording{}).Error)
}
