package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
	"github.com/whxwfx/hxgoai-scaffold/internal/repo"
)

type IntelSources struct{ db repo.IntelSourceStore }

func NewIntelSources(db repo.IntelSourceStore) *IntelSources { return &IntelSources{db} }

func (s *IntelSources) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.IntelSource], error) {
	out, err := s.db.List(ctx, a, q)
	return spec.Paginate(out, &q), ecode.Wrap("IntelSources.List", "", err)
}

type IntelSubscriptions struct{ db repo.IntelSubscriptionStore }

func NewIntelSubscriptions(db repo.IntelSubscriptionStore) *IntelSubscriptions {
	return &IntelSubscriptions{db}
}

func (s *IntelSubscriptions) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.IntelSubscription], error) {
	out, err := s.db.List(ctx, a, q)
	return spec.Paginate(out, &q), ecode.Wrap("IntelSubscriptions.List", "", err)
}

type IntelEvents struct{ db repo.IntelEventStore }

func NewIntelEvents(db repo.IntelEventStore) *IntelEvents { return &IntelEvents{db} }

func (s *IntelEvents) List(ctx context.Context, a spec.AccessScope, q spec.IntelQuery) (*spec.Result[entity.IntelEvent], error) {
	if !validText(q.Region, 80) || !validText(q.Search, 200) {
		return nil, invalid()
	}
	out, err := s.db.List(ctx, a, q)
	return spec.Paginate(out, &q.PageQuery), ecode.Wrap("IntelEvents.List", "", err)
}

func (s *IntelEvents) Articles(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.Result[entity.IntelArticle], error) {
	out, err := s.db.Articles(ctx, a, id, q)
	return spec.Paginate(out, &q), ecode.Wrap("IntelEvents.Articles", "", err)
}

type IntelReview struct{ db repo.IntelImpactStore }

func NewIntelReview(db repo.IntelImpactStore) *IntelReview { return &IntelReview{db} }

func (s *IntelReview) Candidates(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.Result[entity.IntelImpact], error) {
	out, err := s.db.Candidates(ctx, a, id, q)
	return spec.Paginate(out, &q), ecode.Wrap("IntelReview.Candidates", "", err)
}

func (s *IntelReview) List(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.PageQuery) (*spec.Result[entity.IntelImpact], error) {
	out, err := s.db.List(ctx, a, id, q)
	return spec.Paginate(out, &q), ecode.Wrap("IntelReview.List", "", err)
}

type IntelInbox struct{ db repo.IntelNoticeStore }

func NewIntelInbox(db repo.IntelNoticeStore) *IntelInbox { return &IntelInbox{db} }

func (s *IntelInbox) List(ctx context.Context, a spec.AccessScope, q spec.PageQuery) (*spec.Result[entity.IntelNotice], error) {
	out, err := s.db.List(ctx, a, q)
	return spec.Paginate(out, &q), ecode.Wrap("IntelInbox.List", "", err)
}
