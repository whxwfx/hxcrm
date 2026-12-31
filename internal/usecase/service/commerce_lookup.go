package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *ProductCatalog) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.Result[entity.Product], error) {
	v, err := s.db.List(ctx, a, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("ProductCatalog.List", "", err)
}

func (s *QuoteBook) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.Result[entity.Quote], error) {
	v, err := s.db.List(ctx, a, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("QuoteBook.List", "", err)
}

func (s *QuoteBook) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.QuoteView, error) {
	v, err := s.db.Get(ctx, a, id)
	return v, ecode.Wrap("QuoteBook.Get", "", err)
}

func (s *ContractLookup) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.Result[entity.Contract], error) {
	v, err := s.db.List(ctx, a, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("ContractLookup.List", "", err)
}

func (s *ContractLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.ContractView, error) {
	v, err := s.db.Get(ctx, a, id)
	return v, ecode.Wrap("ContractLookup.Get", "", err)
}

func (s *CooperationLookup) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.Result[entity.Cooperation], error) {
	v, err := s.db.List(ctx, a, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("CooperationLookup.List", "", err)
}

func (s *CooperationLookup) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID) (*spec.CooperationView, error) {
	v, err := s.db.Get(ctx, a, id)
	return v, ecode.Wrap("CooperationLookup.Get", "", err)
}

func (s *MetricSources) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.Result[entity.MetricSource], error) {
	v, err := s.db.List(ctx, a, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("MetricSources.List", "", err)
}

func (s *MetricSources) Bindings(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.CommerceQuery) (*spec.Result[entity.MetricBinding], error) {
	v, err := s.db.Bindings(ctx, a, id, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("MetricSources.Bindings", "", err)
}

func (s *MetricSync) List(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.CommerceQuery) (*spec.Result[entity.MetricEvent], error) {
	if q.Period != "" && !validPeriod(q.Period) {
		return nil, invalid()
	}
	v, err := s.db.List(ctx, a, id, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("MetricSync.List", "", err)
}

func (s *MarketAnalysis) List(ctx context.Context, a spec.AccessScope, q spec.CommerceQuery) (*spec.Result[entity.MarketSnapshot], error) {
	if q.Period != "" && !validPeriod(q.Period) {
		return nil, invalid()
	}
	v, err := s.db.List(ctx, a, q)
	return spec.Paginate(v, &q.PageQuery), ecode.Wrap("MarketAnalysis.List", "", err)
}
