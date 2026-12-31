package service

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type ProductCatalog struct{ db repo.ProductStore }

func NewProductCatalog(db repo.ProductStore) *ProductCatalog { return &ProductCatalog{db} }

type QuoteBook struct{ db repo.QuoteStore }

func NewQuoteBook(db repo.QuoteStore) *QuoteBook { return &QuoteBook{db} }

type ContractLookup struct{ db repo.ContractStore }

func NewContractLookup(db repo.ContractStore) *ContractLookup { return &ContractLookup{db} }

type ContractEditor struct{ db repo.ContractStore }

func NewContractEditor(db repo.ContractStore) *ContractEditor { return &ContractEditor{db} }

type CooperationLookup struct{ db repo.CooperationStore }

func NewCooperationLookup(db repo.CooperationStore) *CooperationLookup { return &CooperationLookup{db} }

type CooperationEditor struct {
	db    repo.CooperationStore
	users repo.UserStatusReader
}

func NewCooperationEditor(db repo.CooperationStore, users repo.UserStatusReader) *CooperationEditor {
	return &CooperationEditor{db, users}
}

type MetricSources struct{ db repo.MetricSourceStore }

func NewMetricSources(db repo.MetricSourceStore) *MetricSources { return &MetricSources{db} }

type MetricSync struct{ db repo.MetricEventStore }

func NewMetricSync(db repo.MetricEventStore) *MetricSync { return &MetricSync{db} }

type MarketAnalysis struct{ db repo.MarketStore }

func NewMarketAnalysis(db repo.MarketStore) *MarketAnalysis { return &MarketAnalysis{db} }
