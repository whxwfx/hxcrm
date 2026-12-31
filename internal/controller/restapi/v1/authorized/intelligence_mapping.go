package authorized

import (
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/response"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/entity"
	"github.com/whxwfx/hxgoai-scaffold/internal/domain/spec"
)

func toIntelSource(v entity.IntelSource) response.IntelSource {
	return response.IntelSource{
		ID:         v.ID,
		OrgID:      v.OrgID,
		Name:       v.Name,
		Host:       v.Host,
		Kind:       v.Kind,
		License:    v.License,
		ExpiresAt:  v.ExpiresAt,
		ActorID:    v.ActorID,
		RequestID:  v.RequestID,
		CreatedAt:  v.CreatedAt,
		DisabledAt: v.DisabledAt,
		DisabledBy: v.DisabledBy,
	}
}

func toIntelSubscription(v entity.IntelSubscription) response.IntelSubscription {
	return response.IntelSubscription{
		ID:          v.ID,
		OrgID:       v.OrgID,
		UserID:      v.UserID,
		LineID:      v.LineID,
		SourceID:    v.SourceID,
		Region:      v.Region,
		Industry:    v.Industry,
		Keywords:    v.Keywords,
		RequestID:   v.RequestID,
		CreatedAt:   v.CreatedAt,
		CancelledAt: v.CancelledAt,
	}
}

func toIntelEvent(v entity.IntelEvent) response.IntelEvent {
	return response.IntelEvent{
		ID:         v.ID,
		OrgID:      v.OrgID,
		Issuer:     v.Issuer,
		DocumentNo: v.DocumentNo,
		CreatedAt:  v.CreatedAt,
	}
}

func toIntelArticle(v entity.IntelArticle) response.IntelArticle {
	return response.IntelArticle{
		ID:          v.ID,
		EventID:     v.EventID,
		SourceID:    v.SourceID,
		ExternalID:  v.ExternalID,
		Link:        v.Link,
		Title:       v.Title,
		Body:        v.Body,
		Kind:        v.Kind,
		Original:    v.Original,
		Revision:    v.Revision,
		LineID:      v.LineID,
		Region:      v.Region,
		Keywords:    v.Keywords,
		PublishedAt: v.PublishedAt,
		EffectiveAt: v.EffectiveAt,
		ActorID:     v.ActorID,
		RequestID:   v.RequestID,
		CreatedAt:   v.CreatedAt,
	}
}

func toIntelEdition(v entity.IntelEdition) response.IntelEdition {
	return response.IntelEdition{
		ID:          v.ID,
		EventID:     v.EventID,
		ArticleID:   v.ArticleID,
		Kind:        v.Kind,
		Revision:    v.Revision,
		Title:       v.Title,
		Region:      v.Region,
		LineID:      v.LineID,
		Keywords:    v.Keywords,
		PublishedAt: v.PublishedAt,
		EffectiveAt: v.EffectiveAt,
		State:       v.State,
		Version:     v.Version,
		CreatedAt:   v.CreatedAt,
	}
}

func toIntelDecision(v entity.IntelDecision) response.IntelDecision {
	return response.IntelDecision{
		EditionID: v.EditionID,
		Version:   v.Version,
		Action:    v.Action,
		Note:      v.Note,
		ActorID:   v.ActorID,
		RequestID: v.RequestID,
		CreatedAt: v.CreatedAt,
	}
}

func toIntelImpact(v entity.IntelImpact) response.IntelImpact {
	return response.IntelImpact{
		EditionID:          v.EditionID,
		OpportunityID:      v.OpportunityID,
		BusinessID:         v.BusinessID,
		OwnerID:            v.OwnerID,
		OpportunityVersion: v.OpportunityVersion,
		AssignmentVersion:  v.AssignmentVersion,
		BusinessVersion:    v.BusinessVersion,
		Name:               v.Name,
		Region:             v.Region,
		Reason:             v.Reason,
		Keyword:            v.Keyword,
		ReviewAt:           v.ReviewAt,
	}
}

func toIntelNotice(v entity.IntelNotice) response.IntelNotice {
	return response.IntelNotice{
		ID:        v.ID,
		UserID:    v.UserID,
		EventID:   v.EventID,
		EditionID: v.EditionID,
		Action:    v.Action,
		CreatedAt: v.CreatedAt,
		ReadAt:    v.ReadAt,
	}
}

func toIntelEventView(v spec.IntelEventView) response.IntelEventView {
	return response.IntelEventView{Event: toIntelEvent(v.Event), Editions: project(v.Editions, toIntelEdition), CurrentID: v.CurrentID, Decisions: project(v.Decisions, toIntelDecision)}
}

func toIntelReceiptView(v spec.IntelReceiptView) response.IntelReceiptView {
	return response.IntelReceiptView{EventID: v.EventID, ArticleID: v.ArticleID, EditionID: v.EditionID}
}
