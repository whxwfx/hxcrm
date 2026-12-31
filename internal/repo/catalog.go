package repo

import (
	"context"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

// CatalogReader 按标识读取目录条目。
type CatalogReader interface {
	// FindPublished 在条目不存在或尚未发布时返回 (nil, nil)。
	FindPublished(ctx context.Context, id string) (*entity.CatalogEntry, error)
}
