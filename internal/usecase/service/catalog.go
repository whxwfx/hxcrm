package service

import (
	"context"
	"strings"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase/events"
)

type CatalogService struct {
	repo   repo.CatalogReader
	events events.Publisher
}

func NewCatalog(entries repo.CatalogReader) *CatalogService {
	return &CatalogService{repo: entries}
}

func (s *CatalogService) WithPublisher(pub events.Publisher) *CatalogService {
	s.events = pub
	return s
}

func (s *CatalogService) GetCatalogEntry(ctx context.Context, query spec.CatalogEntryQuery) (spec.CatalogEntryView, error) {
	id := strings.TrimSpace(query.ID)
	if id == "" {
		return spec.CatalogEntryView{}, ecode.E("GetCatalogEntry", ecode.ErrCodeInvalidCatalogID, "", nil)
	}
	entry, err := s.repo.FindPublished(ctx, id)
	if err != nil {
		return spec.CatalogEntryView{}, ecode.Wrap("GetCatalogEntry", "find published catalog entry", err)
	}
	if entry == nil {
		return spec.CatalogEntryView{}, ecode.E("GetCatalogEntry", ecode.ErrCodeCatalogEntryNotFound, "", nil)
	}
	if s.events != nil {
		events.Emit(ctx, s.events, events.EventTypeCatalogRead, map[string]any{"id": entry.ID})
	}
	return spec.CatalogEntryView{ID: entry.ID, Title: entry.Title}, nil
}
