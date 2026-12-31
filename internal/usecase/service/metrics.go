package service

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func validPeriod(period string) bool {
	t, err := time.Parse("2006-01", period)
	return err == nil && t.Year() > 0 && period <= time.Now().UTC().Format("2006-01")
}

func (s *MetricSources) Create(ctx context.Context, a spec.AccessScope, in spec.SourceAuthInput) (uuid.UUID, error) {
	if !orgGrant(in.OrgID, &a, a.Read, a.Directory) {
		return uuid.Nil, denied()
	}
	if in.LineID == uuid.Nil ||
		!required(in.System, 100) ||
		!required(in.Metric, 100) ||
		!required(in.Unit, 50) ||
		!required(in.Permission, 1000) ||
		!in.ExpiresAt.After(time.Now()) {
		return uuid.Nil, invalid()
	}
	v := entity.MetricSource{
		ID:         uuid.New(),
		OrgID:      in.OrgID,
		LineID:     in.LineID,
		System:     strings.TrimSpace(in.System),
		Metric:     strings.TrimSpace(in.Metric),
		Unit:       in.Unit,
		Permission: in.Permission,
		ExpiresAt:  in.ExpiresAt,
		ActorID:    a.ActorID,
		RequestID:  a.RequestID,
	}
	return v.ID, ecode.Wrap("AuthorizeMetrics", "", s.db.Insert(ctx, a, &v))
}

func (s *MetricSources) Bind(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.BindingInput) (uuid.UUID, error) {
	if !required(in.ExternalID, 150) || in.BusinessID == uuid.Nil || !required(in.Evidence, 1000) {
		return uuid.Nil, invalid()
	}
	v := entity.MetricBinding{
		ID:         uuid.New(),
		SourceID:   id,
		ExternalID: strings.TrimSpace(in.ExternalID),
		BusinessID: in.BusinessID,
		Evidence:   in.Evidence,
		ActorID:    a.ActorID,
		RequestID:  a.RequestID,
	}
	return v.ID, ecode.Wrap("BindMetric", "", s.db.InsertBinding(ctx, a, &v))
}

func (s *MetricSync) Sync(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.MetricInput) (*entity.MetricEvent, error) {
	if !required(in.ExternalID, 150) ||
		!required(in.EventID, 150) ||
		!validPeriod(in.Period) ||
		in.Revision < 1 ||
		in.Value == nil ||
		*in.Value < 0 ||
		in.Complete == nil ||
		in.OccurredAt.IsZero() ||
		in.OccurredAt.After(time.Now()) ||
		in.OccurredAt.UTC().Format("2006-01") < in.Period {
		return nil, invalid()
	}
	v := entity.MetricEvent{
		ID:         uuid.New(),
		SourceID:   id,
		ExternalID: strings.TrimSpace(in.ExternalID),
		EventID:    strings.TrimSpace(in.EventID),
		Period:     in.Period,
		Revision:   in.Revision,
		Value:      *in.Value,
		Complete:   *in.Complete,
		OccurredAt: in.OccurredAt.UTC().Truncate(time.Microsecond),
		ActorID:    a.ActorID,
		RequestID:  a.RequestID,
	}
	return &v, ecode.Wrap("SyncMetric", "", s.db.InsertEvent(ctx, a, &v))
}

func (s *MetricSync) Reconcile(ctx context.Context, a spec.AccessScope, id uuid.UUID, in spec.ReconcileInput) (*spec.ReconcileView, error) {
	if !validPeriod(in.Period) || in.Expected < 1 {
		return nil, invalid()
	}
	out, err := s.db.ResolveBindings(ctx, a, id, in.Period, func(events []entity.MetricEvent) (*spec.ReconcileView, error) {
		return summarizedEvents(in.Expected, events)
	})
	return out, ecode.Wrap("ReconcileMetrics", "", err)
}

func summarizedEvents(expected int64, events []entity.MetricEvent) (*spec.ReconcileView, error) {
	v := spec.ReconcileView{Expected: expected, Received: int64(len(events))}
	latest := map[string]entity.MetricEvent{}
	for _, e := range events {
		if v.LatestAt == nil || v.LatestAt.Before(e.CreatedAt) {
			v.LatestAt = &e.CreatedAt
		}
		if e.State != "accepted" {
			v.Isolated++
			continue
		}
		v.Accepted++
		if e.Revision > latest[e.ExternalID].Revision {
			latest[e.ExternalID] = e
		}
	}
	for _, e := range latest {
		if e.Complete {
			if math.MaxInt64-v.Total < e.Value {
				return nil, stale()
			}
			v.Current++
			v.Total += e.Value
		}
	}
	v.Missing = max(0, expected-v.Current)
	return &v, nil
}
