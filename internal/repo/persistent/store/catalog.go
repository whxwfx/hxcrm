package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
)

type CatalogStore struct {
	db *gorm.DB
}

func NewCatalogStore(db *gorm.DB) *CatalogStore {
	return &CatalogStore{db: db}
}

func (s *CatalogStore) FindPublished(ctx context.Context, id string) (*entity.CatalogEntry, error) {
	var entry entity.CatalogEntry
	err := s.db.WithContext(ctx).
		Where("id = ? AND published = ?", id, true).
		Take(&entry).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entry, nil
}
