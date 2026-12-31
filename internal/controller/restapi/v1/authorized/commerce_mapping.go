package authorized

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func toProduct(v entity.Product) response.Product {
	return response.Product{
		ID:         v.ID,
		OrgID:      v.OrgID,
		LineID:     v.LineID,
		Name:       v.Name,
		Unit:       v.Unit,
		Currency:   v.Currency,
		PriceCents: v.PriceCents,
		ActorID:    v.ActorID,
		RequestID:  v.RequestID,
		CreatedAt:  v.CreatedAt,
	}
}

func toQuote(v entity.Quote) response.Quote {
	return response.Quote{
		ID:            v.ID,
		OrgID:         v.OrgID,
		OwnerID:       v.OwnerID,
		BusinessID:    v.BusinessID,
		LineID:        v.LineID,
		OpportunityID: v.OpportunityID,
		PreviousID:    v.PreviousID,
		Revision:      v.Revision,
		Currency:      v.Currency,
		TotalCents:    v.TotalCents,
		ValidUntil:    v.ValidUntil,
		Note:          v.Note,
		RequestID:     v.RequestID,
		CreatedAt:     v.CreatedAt,
	}
}

func toQuoteItem(v entity.QuoteItem) response.QuoteItem {
	return response.QuoteItem{QuoteID: v.QuoteID, ProductID: v.ProductID, ProductName: v.ProductName, Unit: v.Unit, Quantity: v.Quantity, UnitCents: v.UnitCents}
}

func toContract(v entity.Contract) response.Contract {
	return response.Contract{
		ID:                v.ID,
		OrgID:             v.OrgID,
		BusinessID:        v.BusinessID,
		LineID:            v.LineID,
		ResponsibilityID:  v.ResponsibilityID,
		QuoteID:           v.QuoteID,
		PreviousID:        v.PreviousID,
		Kind:              v.Kind,
		Number:            v.Number,
		Terms:             v.Terms,
		Currency:          v.Currency,
		TotalCents:        v.TotalCents,
		StartAt:           v.StartAt,
		EndAt:             v.EndAt,
		DrafterID:         v.DrafterID,
		ReviewerID:        v.ReviewerID,
		SignedAt:          v.SignedAt,
		State:             v.State,
		Outstanding:       v.Outstanding,
		Version:           v.Version,
		CreatedAt:         v.CreatedAt,
		OwnerID:           v.Assignment.OwnerID,
		AssignmentVersion: v.Assignment.Version,
		AssignmentStatus:  v.Assignment.Status,
	}
}

func toContractParty(v entity.ContractParty) response.ContractParty {
	return response.ContractParty{ContractID: v.ContractID, BusinessID: v.BusinessID, Role: v.Role, Name: v.Name, Code: v.Code, Signature: v.Signature}
}

func toContractSite(v entity.ContractSite) response.ContractSite {
	return response.ContractSite{ContractID: v.ContractID, LocationID: v.LocationID, OperationID: v.OperationID, Name: v.Name, Address: v.Address}
}

func toCooperation(v entity.Cooperation) response.Cooperation {
	return response.Cooperation{
		ID:                v.ID,
		OrgID:             v.OrgID,
		BusinessID:        v.BusinessID,
		LineID:            v.LineID,
		CustomerID:        v.CustomerID,
		ContractID:        v.ContractID,
		ResponsibilityID:  v.ResponsibilityID,
		Basis:             v.Basis,
		Scope:             v.Scope,
		State:             v.State,
		Outstanding:       v.Outstanding,
		Version:           v.Version,
		CreatedAt:         v.CreatedAt,
		EndedAt:           v.EndedAt,
		OwnerID:           v.Assignment.OwnerID,
		AssignmentVersion: v.Assignment.Version,
		AssignmentStatus:  v.Assignment.Status,
	}
}

func toRollout(v entity.Rollout) response.Rollout {
	return response.Rollout{
		CooperationID: v.CooperationID,
		LocationID:    v.LocationID,
		OperationID:   v.OperationID,
		InstalledAt:   v.InstalledAt,
		TrainedAt:     v.TrainedAt,
		LiveAt:        v.LiveAt,
	}
}

func toMetricSource(v entity.MetricSource) response.MetricSource {
	return response.MetricSource{
		LastSyncAt: v.LastSyncAt,
		ID:         v.ID,
		OrgID:      v.OrgID,
		LineID:     v.LineID,
		System:     v.System,
		Metric:     v.Metric,
		Unit:       v.Unit,
		Permission: v.Permission,
		ExpiresAt:  v.ExpiresAt,
		ActorID:    v.ActorID,
		RequestID:  v.RequestID,
		CreatedAt:  v.CreatedAt,
	}
}

func toMetricBinding(v entity.MetricBinding) response.MetricBinding {
	return response.MetricBinding{
		ID:         v.ID,
		SourceID:   v.SourceID,
		BusinessID: v.BusinessID,
		ExternalID: v.ExternalID,
		Evidence:   v.Evidence,
		ActorID:    v.ActorID,
		RequestID:  v.RequestID,
		CreatedAt:  v.CreatedAt,
	}
}

func toMetricEvent(v entity.MetricEvent) response.MetricEvent {
	return response.MetricEvent{
		ID:         v.ID,
		SourceID:   v.SourceID,
		EventID:    v.EventID,
		ExternalID: v.ExternalID,
		BindingID:  v.BindingID,
		Period:     v.Period,
		Revision:   v.Revision,
		Value:      v.Value,
		Complete:   v.Complete,
		OccurredAt: v.OccurredAt,
		State:      v.State,
		ActorID:    v.ActorID,
		RequestID:  v.RequestID,
		CreatedAt:  v.CreatedAt,
		ResolvedBy: v.ResolvedBy,
		ResolvedAt: v.ResolvedAt,
	}
}

func toMarketSnapshot(v entity.MarketSnapshot) response.MarketSnapshot {
	return response.MarketSnapshot{
		ID:               v.ID,
		OrgID:            v.OrgID,
		LineID:           v.LineID,
		BatchID:          v.BatchID,
		BrandIDs:         v.BrandIDs,
		Region:           v.Region,
		Definition:       v.Definition,
		Period:           v.Period,
		SourceID:         v.SourceID,
		Baseline:         v.Baseline,
		DenominatorKnown: v.DenominatorKnown,
		ActorID:          v.ActorID,
		RequestID:        v.RequestID,
		CreatedAt:        v.CreatedAt,
	}
}

func toMarketRow(v entity.MarketRow) response.MarketRow {
	return response.MarketRow{
		SnapshotID:      v.SnapshotID,
		BusinessID:      v.BusinessID,
		Name:            v.Name,
		Latitude:        v.Latitude,
		Longitude:       v.Longitude,
		Leads:           v.Leads,
		Converted:       v.Converted,
		Opportunities:   v.Opportunities,
		Won:             v.Won,
		Lost:            v.Lost,
		Paused:          v.Paused,
		Signed:          v.Signed,
		SignedSites:     v.SignedSites,
		Covered:         v.Covered,
		LiveSites:       v.LiveSites,
		Churned:         v.Churned,
		CurrentValue:    v.CurrentValue,
		BaselineValue:   v.BaselineValue,
		Comparison:      v.Comparison,
		CurrentEventID:  v.CurrentEventID,
		BaselineEventID: v.BaselineEventID,
	}
}

func toQuoteView(v spec.QuoteView) response.QuoteView {
	return response.QuoteView{Quote: toQuote(v.Quote), Items: project(v.Items, toQuoteItem)}
}

func toContractView(v spec.ContractView) response.ContractView {
	return response.ContractView{
		Contract: toContract(v.Contract),
		Parties:  project(v.Parties, toContractParty),
		Sites:    project(v.Sites, toContractSite),
		History:  project(v.History, toSalesChange),
		Quote:    toQuoteView(v.Quote),
	}
}

func toCooperationView(v spec.CooperationView) response.CooperationView {
	return response.CooperationView{
		Cooperation: toCooperation(v.Cooperation),
		Sites:       project(v.Sites, toRollout),
		Members:     v.Members,
		History:     project(v.History, toSalesChange),
		Live:        v.Live,
	}
}

func toReconcileView(v spec.ReconcileView) response.ReconcileView {
	return response.ReconcileView{
		Expected: v.Expected,
		Received: v.Received,
		Isolated: v.Isolated,
		Accepted: v.Accepted,
		Current:  v.Current,
		Missing:  v.Missing,
		Total:    v.Total,
		LatestAt: v.LatestAt,
	}
}

func toMarketSummaryView(v spec.MarketSummaryView) response.MarketSummaryView {
	return response.MarketSummaryView{
		Sample:        v.Sample,
		Unlocated:     v.Unlocated,
		Signed:        v.Signed,
		SignedSites:   v.SignedSites,
		Covered:       v.Covered,
		LiveSites:     v.LiveSites,
		Churned:       v.Churned,
		Leads:         v.Leads,
		Converted:     v.Converted,
		Opportunities: v.Opportunities,
		Won:           v.Won,
		Lost:          v.Lost,
		Paused:        v.Paused,
		Declined:      v.Declined,
		Missing:       v.Missing,
		ZeroBaseline:  v.ZeroBaseline,
		Coverage:      v.Coverage,
		Conversion:    v.Conversion,
		WinRate:       v.WinRate,
	}
}

func toMarketView(v spec.MarketView) response.MarketView {
	return response.MarketView{Snapshot: toMarketSnapshot(v.Snapshot), Rows: response.MapResult(v.Rows, toMarketRow), Summary: toMarketSummaryView(v.Summary)}
}
