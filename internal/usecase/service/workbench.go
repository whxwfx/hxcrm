package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *Workbench) Settings(ctx context.Context, a spec.AccessScope) (entity.ReminderSetting, error) {
	v, err := s.desk.GetSetting(ctx, a.ActorID)
	return v, ecode.Wrap("Settings", "", err)
}
func (s *Workbench) Configure(ctx context.Context, a spec.AccessScope, in spec.SettingInput) error {
	switch in.Frequency {
	case "off", "once", "hourly", "daily":
	default:
		return invalid()
	}
	if in.OffsetMinutes < -720 || in.OffsetMinutes > 840 || in.QuietStart < 0 || in.QuietStart >= 1440 || in.QuietEnd < 0 || in.QuietEnd >= 1440 {
		return invalid()
	}
	p := entity.ReminderSetting{UserID: a.ActorID, Frequency: in.Frequency, QuietStart: in.QuietStart, QuietEnd: in.QuietEnd, OffsetMinutes: in.OffsetMinutes}
	return ecode.Wrap("Configure", "", s.desk.SaveSetting(ctx, &p))
}
func (s *Workbench) Get(ctx context.Context, a spec.AccessScope, q spec.SalesQuery) (*spec.WorkbenchView, error) {
	pref, err := s.Settings(ctx, a)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	offset := time.Duration(pref.OffsetMinutes) * time.Minute
	start := now.Add(offset).Truncate(24 * time.Hour).Add(-offset)
	v, err := s.desk.Counts(ctx, a, start, start.Add(24*time.Hour), now)
	if err != nil {
		return nil, ecode.Wrap("WorkCounts", "", err)
	}
	q.Personal = true
	list, err := s.tasks.List(ctx, a, q)
	v.Tasks = spec.Paginate(list, &q.PageQuery)
	return &v, ecode.Wrap("Workbench", "", err)
}

func (s *Inbox) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.SalesNotice], error) {
	list, err := s.notices.List(ctx, a, q)
	return spec.Paginate(list, &q), ecode.Wrap("Inbox", "", err)
}
func (s *Inbox) Open(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.SalesTaskView, error) {
	n, err := s.notices.Get(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("Notice", "", err)
	}
	v, err := s.tasks.Get(ctx, a, n.TaskID)
	if err != nil {
		return nil, ecode.Wrap("NoticeTarget", "", err)
	}
	if v.Task.Assignment.OwnerID == nil || *v.Task.Assignment.OwnerID != a.ActorID || v.Task.Assignment.Status != entity.Assigned {
		return nil, denied()
	}
	return v, nil
}
func (s *Inbox) Read(ctx context.Context, a spec.AccessScope, id uuid.UUID) error {
	return ecode.Wrap("ReadNotice", "", s.notices.SetRead(ctx, a, id))
}

func reminderCycle(p entity.ReminderSetting, now time.Time) string {
	local := now.UTC().Add(time.Duration(p.OffsetMinutes) * time.Minute)
	minute := local.Hour()*60 + local.Minute()
	if p.QuietStart < p.QuietEnd && minute >= p.QuietStart && minute < p.QuietEnd || p.QuietStart > p.QuietEnd && (minute >= p.QuietStart || minute < p.QuietEnd) {
		return ""
	}
	switch p.Frequency {
	case "once":
		return "once"
	case "daily":
		return local.Format(time.DateOnly)
	case "hourly":
		return local.Format("2006-01-02T15")
	}
	return ""
}

// 每轮从数据库读取到期负责人，按接收人逐一复查状态和权限。单人失败不阻塞其他人。
func (s *ReminderWorker) Run(ctx context.Context, now time.Time) (int64, error) {
	if err := s.attachments.DeleteExpired(ctx, now); err != nil {
		return 0, ecode.Wrap("AttachmentRetention", "", err)
	}
	ids, err := s.queue.Owners(ctx, now)
	if err != nil {
		return 0, ecode.Wrap("ReminderRecipients", "", err)
	}
	var sent int64
	var first error
	for _, id := range ids {
		if ctx.Err() != nil {
			return sent, ctx.Err()
		}
		n, err := s.deliver(ctx, id, now)
		if err != nil && first == nil && ecode.CodeOf(err) != ecode.ErrCodeForbidden {
			first = err
		}
		sent += n
	}
	return sent, ecode.Wrap("ReminderDelivery", "", first)
}
func (s *ReminderWorker) deliver(ctx context.Context, id uuid.UUID, now time.Time) (int64, error) {
	p, err := s.desk.GetSetting(ctx, id)
	if err != nil {
		return 0, err
	}
	cycle := reminderCycle(p, now)
	if cycle == "" {
		return 0, nil
	}
	active, err := s.users.IsActive(ctx, id)
	if err != nil || !active {
		return 0, err
	}
	a, err := salesGrant(ctx, s.policies, salesPolicy(id, "read"))
	if err != nil {
		return 0, err
	}
	if err := salesPermissions(ctx, s.policies, a, "read"); err != nil {
		return 0, err
	}
	return s.queue.InsertDue(ctx, *a, now, cycle, p.UpdatedAt)
}
