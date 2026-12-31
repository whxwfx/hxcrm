package usecase

import (
	"context"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/service"
)

// CatalogUseCase 读取已发布的目录条目。
type CatalogUseCase interface {
	GetCatalogEntry(ctx context.Context, query spec.CatalogEntryQuery) (spec.CatalogEntryView, error)
}

func NewCatalog(entries repo.CatalogReader, pub events.Publisher) CatalogUseCase {
	return service.NewCatalog(entries).WithPublisher(pub)
}
