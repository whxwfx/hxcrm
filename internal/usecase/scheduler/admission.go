package scheduler

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/whxwfx/hxgoai-scaffold/pkg/task"
)

type runCoordinator interface {
	ClaimRun(context.Context, string, time.Time, time.Time, uuid.UUID, time.Duration) (bool, error)
	ReleaseRun(context.Context, string, uuid.UUID) error
}

func (a *Admin) admission(store runCoordinator) task.Admission {
	return func(ctx context.Context, name string, spec task.TaskOptions, slot time.Time) (func(), bool, error) {
		// Builtins include node-local jobs (e.g. authz refresh); their repositories
		// already use business-specific locking when cross-node exclusion is needed.
		if !spec.Managed || a.engine.IsBuiltin(name) {
			return nil, true, nil
		}
		token := uuid.New()
		var lease time.Duration
		if spec.Policy != task.AllowConcurrent {
			lease = time.Duration(spec.Retry+1) * (spec.Timeout + 30*time.Second)
		}
		claim, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		ok, err := store.ClaimRun(claim, name, spec.Revision, slot.UTC().Truncate(time.Second), token, lease)
		if !ok || err != nil || lease == 0 {
			return nil, ok, err
		}
		return func() {
			release, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			if err := store.ReleaseRun(release, name, token); err != nil {
				a.log.Error("task lease release failed", zap.String("task", name), zap.Error(err))
			}
		}, true, nil
	}
}
