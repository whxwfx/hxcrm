package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type dueSender interface {
	Send(context.Context, spec.AccessScope, uuid.UUID, spec.PilotDecisionInput) (*entity.Communication, error)
}
type liveRunner interface {
	Run(context.Context, spec.AccessScope, uuid.UUID) (*entity.RuleRun, error)
}
type PilotWorker struct {
	q repo.PilotQueue
	p repo.PolicyReader
	u repo.UserStatusReader
	d dueSender
	x liveRunner
}

func NewPilotWorker(q repo.PilotQueue, p repo.PolicyReader, u repo.UserStatusReader, d dueSender, x liveRunner) *PilotWorker {
	return &PilotWorker{q, p, u, d, x}
}

func (s *PilotWorker) Tick(ctx context.Context) error {
	now := time.Now().UTC()
	if err := s.q.Purge(ctx, now); err != nil {
		return ecode.Wrap("PurgeRecording", "", err)
	}
	work, err := s.q.Due(ctx, now)
	if err != nil {
		return ecode.Wrap("PilotDue", "", err)
	}
	for _, item := range work {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := s.process(ctx, item); err != nil && ecode.CodeOf(err) != ecode.ErrCodeConflict {
			slog.WarnContext(ctx, "通信或规则等待复核", "kind", item.Kind, "id", item.ID, "code", ecode.CodeOf(err))
		}
	}
	return nil
}
func (s *PilotWorker) process(ctx context.Context, item spec.PilotWork) error {
	ok, err := s.u.IsActive(ctx, item.ActorID)
	if err != nil {
		return err
	}
	if !ok {
		return denied()
	}
	a := spec.AccessScope{ActorID: item.ActorID, RequestID: uuid.NewString()}
	if item.Kind == "rule" {
		g, err := pilotGrant(ctx, s.p, a, "crm.automation", "execute")
		if err != nil {
			return err
		}
		_, err = s.x.Run(ctx, *g, item.ID)
		return err
	}
	g, err := pilotGrant(ctx, s.p, a, "crm.communication", "dispatch")
	if err != nil {
		return err
	}

	_, err = s.d.Send(ctx, *g, item.ID, spec.PilotDecisionInput{Version: item.Version, Action: "send", Note: "预约到期"})
	return err
}
