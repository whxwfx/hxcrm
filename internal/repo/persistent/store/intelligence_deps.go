package store

import (
	"gorm.io/gorm"
)

type IntelSourceStore struct{ db *gorm.DB }

func NewIntelSourceStore(db *gorm.DB) *IntelSourceStore { return &IntelSourceStore{db} }

type IntelSubscriptionStore struct{ db *gorm.DB }

func NewIntelSubscriptionStore(db *gorm.DB) *IntelSubscriptionStore {
	return &IntelSubscriptionStore{db}
}

type IntelEventStore struct{ db *gorm.DB }

func NewIntelEventStore(db *gorm.DB) *IntelEventStore { return &IntelEventStore{db} }

type IntelImpactStore struct{ db *gorm.DB }

func NewIntelImpactStore(db *gorm.DB) *IntelImpactStore { return &IntelImpactStore{db} }

type IntelNoticeStore struct{ db *gorm.DB }

func NewIntelNoticeStore(db *gorm.DB) *IntelNoticeStore { return &IntelNoticeStore{db} }
