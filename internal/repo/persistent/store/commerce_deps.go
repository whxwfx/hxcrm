package store

import (
	"gorm.io/gorm"
)

type ProductStore struct{ db *gorm.DB }

func NewProductStore(db *gorm.DB) *ProductStore { return &ProductStore{db} }

type QuoteStore struct{ db *gorm.DB }

func NewQuoteStore(db *gorm.DB) *QuoteStore { return &QuoteStore{db} }

type ContractStore struct{ db *gorm.DB }

func NewContractStore(db *gorm.DB) *ContractStore { return &ContractStore{db} }

type CooperationStore struct{ db *gorm.DB }

func NewCooperationStore(db *gorm.DB) *CooperationStore { return &CooperationStore{db} }

type MetricSourceStore struct{ db *gorm.DB }

func NewMetricSourceStore(db *gorm.DB) *MetricSourceStore { return &MetricSourceStore{db} }

type MetricEventStore struct{ db *gorm.DB }

func NewMetricEventStore(db *gorm.DB) *MetricEventStore { return &MetricEventStore{db} }

type MarketStore struct{ db *gorm.DB }

func NewMarketStore(db *gorm.DB) *MarketStore { return &MarketStore{db} }
