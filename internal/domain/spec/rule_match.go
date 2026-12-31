package spec

import (
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

// 时间窗限制执行，延迟从事件发生时算起。模拟、执行和交付前使用同一条件。
func (f *RuleFactView) Evaluate(r entity.AutomationRule, now time.Time) {
	f.Matched = false
	switch {
	case f.EventID == uuid.Nil:
		f.Reason = "no_event"
	case !f.Complete:
		f.Reason = "incomplete"
	case r.Trigger == "decline" && f.Previous-f.Value < r.Threshold:
		f.Reason = "below_threshold"
	case now.Before(r.StartsAt) || !now.Before(r.EndsAt):
		f.Reason = "outside_window"
	case now.Before(f.OccurredAt.Add(time.Duration(r.DelayMinutes) * time.Minute)):
		f.Reason = "waiting"
	default:
		f.Matched = true
		f.Reason = "matched"
	}
}
