package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func (s *MarketAnalysis) Create(ctx context.Context, a spec.AccessScope, in spec.MarketInput) (uuid.UUID, error) {
	if !orgGrant(in.OrgID, &a, a.Read, a.Directory, a.Sales, a.Commerce, a.Relations) || in.SourceID != nil && (a.Metrics == nil || !orgGrant(in.OrgID, a.Metrics)) {
		return uuid.Nil, denied()
	}
	if !validPeriod(in.Period) ||
		in.LineID == uuid.Nil ||
		!required(in.Region, 120) ||
		!required(in.Definition, 1500) ||
		len(in.Targets) > 10000 ||
		!uniqueReferences(in.BrandIDs) ||
		len(in.Targets)+len(in.BrandIDs) == 0 {
		return uuid.Nil, invalid()
	}
	if in.SourceID == nil && in.Baseline != "" || in.SourceID != nil && (!validPeriod(in.Baseline) || in.Baseline >= in.Period) {
		return uuid.Nil, invalid()
	}
	points := map[uuid.UUID]spec.MarketTargetInput{}
	for _, t := range in.Targets {
		if t.BusinessID == uuid.Nil ||
			(t.Longitude == nil) != (t.Latitude == nil) ||
			t.Latitude != nil && (*t.Latitude < -90 ||
				*t.Latitude > 90 ||
				*t.Longitude < -180 ||
				*t.Longitude > 180) {
			return uuid.Nil, invalid()
		}
		if prior, ok := points[t.BusinessID]; ok && prior.Latitude != nil {
			if t.Latitude != nil && (*prior.Latitude != *t.Latitude || *prior.Longitude != *t.Longitude) {
				return uuid.Nil, invalid()
			}
			continue
		}
		points[t.BusinessID] = t
	}
	now := time.Now().UTC()
	data, err := s.db.LoadFacts(ctx, a, in, now)
	if err != nil {
		return uuid.Nil, ecode.Wrap("MarketFacts", "", err)
	}
	if len(data.Targets) == 0 || len(data.Targets) > 10000 {
		return uuid.Nil, invalid()
	}
	snap := entity.MarketSnapshot{
		ID:               uuid.New(),
		OrgID:            in.OrgID,
		LineID:           in.LineID,
		BatchID:          in.BatchID,
		BrandIDs:         append([]uuid.UUID{}, in.BrandIDs...),
		Region:           in.Region,
		Definition:       in.Definition,
		Period:           in.Period,
		SourceID:         in.SourceID,
		Baseline:         in.Baseline,
		DenominatorKnown: in.DenominatorKnown,
		ActorID:          a.ActorID,
		RequestID:        a.RequestID,
		CreatedAt:        now,
	}
	rows := marketRows(snap, data, points)
	return snap.ID, ecode.Wrap("SaveMarket", "", s.db.Insert(ctx, a, &snap, rows))
}

func marketRows(snap entity.MarketSnapshot, d *spec.MarketDataView, points map[uuid.UUID]spec.MarketTargetInput) []entity.MarketRow {
	rows := make([]entity.MarketRow, len(d.Targets))
	byBusiness := map[uuid.UUID]*entity.MarketRow{}
	for i, b := range d.Targets {
		p := points[b.ID]
		rows[i] = entity.MarketRow{SnapshotID: snap.ID, BusinessID: b.ID, Name: b.Name, Latitude: p.Latitude, Longitude: p.Longitude, Comparison: "none"}
		byBusiness[b.ID] = &rows[i]
	}
	for _, l := range d.Leads {
		if l.State == "invalid" {
			continue
		}
		r := byBusiness[l.BusinessID]
		r.Leads++
		if l.State == "converted" {
			r.Converted++
		}
	}
	opportunities := map[uuid.UUID]*entity.MarketRow{}
	for _, o := range d.Opportunities {
		r := byBusiness[o.BusinessID]
		opportunities[o.ID] = r
		switch o.State {
		case "paused":
			r.Paused++
		case "active":
			r.Opportunities++
		}
	}
	for _, o := range d.Outcomes {
		r := opportunities[o.ResourceID]
		switch o.Action {
		case "win":
			r.Won++
		case "lose":
			r.Lost++
		}
	}
	contracts := map[uuid.UUID]*entity.MarketRow{}
	for _, c := range d.Contracts {
		r := byBusiness[c.BusinessID]
		r.Signed = true
		contracts[c.ID] = r
	}
	// 同一主体的续约和补充协议可能多次包含同一场所。
	seen := map[[2]uuid.UUID]bool{}
	for _, site := range d.SignedSites {
		r := contracts[site.ContractID]
		key := [2]uuid.UUID{r.BusinessID, site.LocationID}
		if !seen[key] {
			r.SignedSites++
			seen[key] = true
		}
	}
	current := map[uuid.UUID]*entity.MarketRow{}
	open := map[uuid.UUID]bool{}
	for _, c := range d.Cooperations {
		r := byBusiness[c.BusinessID]
		if c.State == "terminated" {
			r.Churned = true
			continue
		}
		open[c.BusinessID] = true
		if c.State == "running" {
			current[c.ID] = r
		}
	}
	for _, x := range d.Rollouts {
		if r := current[x.CooperationID]; r != nil && x.LiveAt != nil {
			r.LiveSites++
			r.Covered = true
		}
	}
	for id := range open {
		byBusiness[id].Churned = false
	}
	if snap.SourceID != nil {
		compareMetrics(rows, snap.Period, d)
	}
	return rows
}

func compareMetrics(rows []entity.MarketRow, period string, d *spec.MarketDataView) {
	business := map[uuid.UUID]uuid.UUID{}
	for _, b := range d.Bindings {
		business[b.ID] = b.BusinessID
	}
	current, base := map[uuid.UUID]entity.MetricEvent{}, map[uuid.UUID]entity.MetricEvent{}
	for _, e := range d.Events {
		if e.BindingID == nil || e.State != "accepted" {
			continue
		}
		id := business[*e.BindingID]
		dest := base
		if e.Period == period {
			dest = current
		}
		if e.Revision > dest[id].Revision {
			dest[id] = e
		}
	}
	for i := range rows {
		r := &rows[i]
		c, b := current[r.BusinessID], base[r.BusinessID]
		if c.ID != uuid.Nil {
			r.CurrentEventID = &c.ID
		}
		if b.ID != uuid.Nil {
			r.BaselineEventID = &b.ID
		}
		if c.Complete {
			r.CurrentValue = &c.Value
		}
		if b.Complete {
			r.BaselineValue = &b.Value
		}
		switch {
		case !c.Complete || !b.Complete:
			r.Comparison = "missing"
		case b.Value == 0:
			r.Comparison = "zero_baseline"
		case c.Value < b.Value:
			r.Comparison = "declined"
		default:
			r.Comparison = "stable_or_up"
		}
	}
}

func ratio(n, d int) *float64 {
	if d <= 0 {
		return nil
	}
	v := float64(n) / float64(d)
	return &v
}

func marketSummary(rows []entity.MarketRow, known bool) spec.MarketSummaryView {
	v := spec.MarketSummaryView{Sample: len(rows)}
	for _, r := range rows {
		if r.Latitude == nil {
			v.Unlocated++
		}
		if r.Signed {
			v.Signed++
		}
		if r.Covered {
			v.Covered++
		}
		if r.Churned {
			v.Churned++
		}
		v.SignedSites += r.SignedSites
		v.LiveSites += r.LiveSites
		v.Leads += r.Leads
		v.Converted += r.Converted
		v.Opportunities += r.Opportunities
		v.Won += r.Won
		v.Lost += r.Lost
		v.Paused += r.Paused
		switch r.Comparison {
		case "missing":
			v.Missing++
		case "zero_baseline":
			v.ZeroBaseline++
		case "declined":
			v.Declined++
		}
	}
	if known {
		v.Coverage = ratio(v.Covered, v.Sample)
	}
	v.Conversion = ratio(v.Converted, v.Leads)
	v.WinRate = ratio(v.Won, v.Won+v.Lost)
	return v
}

func (s *MarketAnalysis) Get(ctx context.Context, a spec.AccessScope, id uuid.UUID, q spec.CommerceQuery) (*spec.MarketView, error) {
	snap, rows, err := s.db.Rows(ctx, a, id)
	if err != nil {
		return nil, ecode.Wrap("ReadMarket", "", err)
	}
	q.Sanitize()
	start := min(q.GetOffset(), len(rows))
	end := min(len(rows), start+q.GetLimit())
	list := spec.NewListResult(rows[start:end], int64(len(rows)))
	return &spec.MarketView{Snapshot: *snap, Rows: spec.Paginate(&list, &q.PageQuery), Summary: marketSummary(rows, snap.DenominatorKnown)}, nil
}

func (s *MarketAnalysis) Export(ctx context.Context, a spec.AccessScope, id uuid.UUID) ([]entity.MarketRow, error) {
	_, rows, err := s.db.Rows(ctx, a, id)
	return rows, ecode.Wrap("ExportMarket", "", err)
}
