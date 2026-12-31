package repo

import (
	"context"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

// ScheduledTaskRepo 定时任务仓储（前端定义的执行时机）。
type ScheduledTaskRepo interface {
	List(ctx context.Context) ([]entity.ScheduledTask, error)
	Get(ctx context.Context, name string) (*entity.ScheduledTask, error)
	Create(ctx context.Context, row *entity.ScheduledTask) error
	CreateIfAbsent(context.Context, *entity.ScheduledTask) (bool, error)
	Update(ctx context.Context, row *entity.ScheduledTask) error
	Delete(ctx context.Context, name string) error
	// EncryptLegacy 加密存量的明文 HTTP 任务配置，返回本次加密的行数。重复调用不改写已加密的行。
	EncryptLegacy(ctx context.Context) (int, error)
}
